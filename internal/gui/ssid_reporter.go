package gui

import (
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/imonior/wireguide-plus/internal/ipc"
	"github.com/imonior/wireguide-plus/internal/wifi"
)

// ssidReprobeCh carries coalesced re-probe requests raised by the helper's
// EventSSIDUnavailable notice. A burst of blind episodes collapses to one
// pending request: the re-probe loop itself runs the backoff sequence.
// ssidReprobeCh 承载 helper 的 EventSSIDUnavailable 触发的重探测请求，
// 合并请求：一连串 blind 事件只留下一个待处理项，退避序列由循环自身负责。
var ssidReprobeCh = make(chan struct{}, 1)

// RequestSSIDReprobe asks the GUI to re-read and report the current SSID.
// Called by the event bridge when automation reports an ssid-blind episode
// (a Wi-Fi uplink is up but no SSID value could be read). Non-blocking and
// coalesced — repeated notices while a re-probe is pending are dropped.
// No-op off macOS: the helper reads SSID itself there (the poll in
// wifi.Monitor), so it self-heals on the next 5 s tick and no GUI probe is
// needed — and there is no consumer for the request on those platforms.
// 请求 GUI 重新读取并上报当前 SSID。事件桥收到 ssid-blind（有 WiFi 链路但
// 读不到 SSID）时调用。非阻塞且合并——重探测进行中的重复通知会被丢弃。
// 非 macOS 为空操作：helper 自己读取 SSID（wifi.Monitor 轮询），下个 5 秒
// 周期即可自愈，无需 GUI 探测；这些平台上也没有该请求的消费者。
func RequestSSIDReprobe() {
	if runtime.GOOS != "darwin" {
		return
	}
	select {
	case ssidReprobeCh <- struct{}{}:
	default:
	}
}

// startSSIDReporter forwards the current SSID to the helper via
// MethodReportSSID. This is required on macOS 14+ because the helper
// (root LaunchDaemon) cannot read SSID via CoreWLAN — Location Services
// permission is scoped to the GUI .app bundle. On non-darwin platforms
// this is a no-op since the helper can read SSID directly.
//
// Prefers CoreWLAN's event-driven CWEventDelegate subscription (wakes
// only when the SSID actually changes — saves ~17k cgo round trips/day
// vs the previous 5 s polling loop). Falls back to polling if the
// event subscription fails (e.g., Location Services not yet granted).
//
// done: closed when the GUI is shutting down. The reporter exits cleanly.
// wg: caller has already Add(1)-d before invoking; the reporter calls
// Done() on exit so the GUI shutdown path can Wait() for clean termination.
func startSSIDReporter(clients *ipc.ClientHolder, done <-chan struct{}, wg *sync.WaitGroup) {
	go func() {
		defer wg.Done()
		if runtime.GOOS != "darwin" {
			return
		}
		// Re-probe loop: on macOS only the GUI can read SSID, so the
		// helper's fail-closed decision can only be resolved by a fresh
		// report from here. Backoff avoids a tight loop while Location
		// permission is still missing; one non-empty read ends this
		// episode (the report re-triggers automation evaluation).
		// 重探测循环：macOS 上只有 GUI 能读 SSID，helper 的 fail-closed
		// 只能靠这里的新上报解除。退避避免在权限未授予时空转；
		// 读到非空值即结束本轮（上报会重新触发自动化评估）。
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				case <-ssidReprobeCh:
				}
				// Keep probing until a value arrives or the app exits. The
				// helper emits the request only on the blind edge, so a
				// bounded burst would leave a tunnel held forever when the
				// user grants Location permission after the burst ended.
				// Back off to a 15 s cap; CoreWLAN reads are cheap and this
				// loop stays idle unless a blind episode was announced.
				// 持续探测直到读到 SSID 或应用退出。helper 只在 blind 边沿
				// 发请求，有限次重试会在用户晚于重试窗口授权时永久卡住隧道。
				// 退避上限 15 秒；CoreWLAN 读取开销很小，且该循环只在收到
				// blind 通知后才运行。
				backoff := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second}
				for attempt := 1; ; attempt++ {
					d := backoff[len(backoff)-1]
					if attempt <= len(backoff) {
						d = backoff[attempt-1]
					}
					select {
					case <-done:
						return
					case <-time.After(d):
					}
					if s := wifi.CurrentSSID(); s != "" {
						reportSSID(clients, s)
						slog.Info("SSID re-probe recovered", "ssid", s, "attempt", attempt)
						break
					}
				}
			}
		}()
		last := wifi.CurrentSSID()
		// Send the initial SSID immediately so the helper starts with the right state.
		reportSSID(clients, last)
		if last == "" {
			// At GUI launch CoreWLAN sometimes reads "" (Location Services
			// warm-up, or we raced a helper upgrade). The event loop below
			// only fires on CHANGE, so an already-associated machine would
			// otherwise leave the helper SSID-less until the next roam —
			// observed live as `ssid=(none)` right after a dev upgrade.
			// Retry briefly until a real value appears.
			wg.Add(1)
			go func() {
				defer wg.Done()
				for _, d := range []time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second} {
					select {
					case <-done:
						return
					case <-time.After(d):
					}
					if s := wifi.CurrentSSID(); s != "" {
						reportSSID(clients, s)
						return
					}
				}
			}()
		}

		if ch, err := wifi.StartCoreWLANSSIDMonitor(); err == nil {
			slog.Info("SSID reporter started (event-driven via CoreWLAN)")
			defer wifi.StopCoreWLANSSIDMonitor()
			for {
				select {
				case <-done:
					return
				case ssid, ok := <-ch:
					if !ok {
						// Channel unexpectedly closed — degrade to polling.
						slog.Warn("SSID event channel closed; falling back to poll")
						pollSSID(clients, done, last)
						return
					}
					if ssid == last {
						continue
					}
					last = ssid
					reportSSID(clients, ssid)
				}
			}
		}
		slog.Info("SSID reporter started (polling)")
		pollSSID(clients, done, last)
	}()
}

func pollSSID(clients *ipc.ClientHolder, done <-chan struct{}, last string) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}
		current := wifi.CurrentSSID()
		if current == last {
			continue
		}
		last = current
		reportSSID(clients, current)
	}
}

func reportSSID(clients *ipc.ClientHolder, ssid string) {
	c := clients.Get()
	if c == nil {
		return
	}
	if err := c.Call(ipc.MethodReportSSID, ipc.ReportSSIDRequest{SSID: ssid}, nil); err != nil {
		slog.Debug("SSID report to helper failed", "error", err)
	}
}

// ResendSSIDToHelper pushes the CURRENT SSID to the helper once. Called by
// the health monitor right after it reconnects to a (re)started helper: a
// fresh helper process starts with no SSID, and the event-driven reporter
// above only sends on CHANGE — so without this, a helper restart under a
// running GUI would leave SSID rules dead until the next real Wi-Fi
// transition. Only a non-empty SSID is sent: "" here just means the GUI
// couldn't read it (permission, momentary), and reporting that would
// clobber nothing-into-nothing at best.
func ResendSSIDToHelper(clients *ipc.ClientHolder) {
	if runtime.GOOS != "darwin" {
		return
	}
	if ssid := wifi.CurrentSSID(); ssid != "" {
		reportSSID(clients, ssid)
		slog.Info("re-sent SSID to restarted helper", "ssid", ssid)
	}
}
