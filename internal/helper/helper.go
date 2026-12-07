// Package helper implements the privileged helper process.
// Runs as root/admin, accepts RPC calls from the GUI, manages tunnel + firewall.
//
// The package is split across three files:
//   - helper.go   (this file) — Helper struct + Run() lifecycle
//   - handlers.go — RPC method handlers
//   - events.go   — status diff + broadcast loop, status conversion
//
// Architectural note: helper imports internal/storage on purpose, scoped to
// two operations:
//
//  1. Tunnel.Rename — atomic "check active + rename .conf" under connectMu;
//     moving the file ops to the GUI would open a TOCTOU window with the
//     wifi-rule auto-connect path.
//  2. wifi-rule auto-connect — Load(name) to fetch the cfg for tunnels the
//     user hasn't opened via the GUI yet. Pushing cfgs from GUI to helper
//     would race the very first SSID transition right after launch.
//
// Storage usage is therefore intentional and minimal; no other privileged
// code path touches the user's home directory.
package helper

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/imonior/wireguide-plus/internal/domain"
	"github.com/imonior/wireguide-plus/internal/firewall"
	"github.com/imonior/wireguide-plus/internal/ipc"
	"github.com/imonior/wireguide-plus/internal/network"
	"github.com/imonior/wireguide-plus/internal/reconnect"
	"github.com/imonior/wireguide-plus/internal/storage"
	"github.com/imonior/wireguide-plus/internal/tunnel"
	"github.com/imonior/wireguide-plus/internal/wifi"
)

// goSafe runs fn in a goroutine with panic recovery. Without this, a panic
// in ANY helper goroutine crashes the whole process — which is exactly what
// we've been unable to diagnose because the helper dies silently with no log
// trail. Every background goroutine in the helper should be started via this
// wrapper so panics are captured, logged, and surfaced instead of vanishing.
// goSafe runs fn in a goroutine with panic recovery and automatic restart.
// If fn panics, the panic is logged and fn is restarted after a 1-second
// backoff, up to maxRestarts times. This ensures critical background loops
// (like the event broadcast loop) survive transient panics instead of dying
// permanently. If fn returns normally (no panic), it is NOT restarted.
//
// When the restart budget is exhausted, broadcast EventCriticalError so the
// GUI can surface a banner — otherwise the helper appears alive but key
// loops are silently dead and the user has no warning.
func (h *Helper) goSafe(name string, fn func()) {
	const maxRestarts = 5
	go func() {
		var lastPanic string
		for attempt := 0; attempt <= maxRestarts; attempt++ {
			panicked := true
			func() {
				defer func() {
					if r := recover(); r != nil {
						lastPanic = fmt.Sprintf("%v", r)
						slog.Error("goroutine panic (will restart)",
							"where", name,
							"panic", lastPanic,
							"stack", string(debug.Stack()),
							"attempt", attempt+1,
							"max", maxRestarts+1)
					}
				}()
				fn()
				panicked = false
			}()
			if !panicked {
				return // fn returned normally — done.
			}
			// Jittered backoff: 500ms-1500ms. Without jitter, if multiple
			// background loops panic from a common cause (e.g. a shared
			// nil dependency), all of them sleep the exact same 1s and
			// wake up together — repeating the panic in lockstep and
			// freezing the helper for the full restart budget. Jitter
			// staggers wakeups so transient ordering issues can resolve.
			// math/rand is intentional here — predictable randomness is
			// fine for jitter (gosec G404 would flag any math/rand; the
			// security threat model doesn't apply to a sleep timer).
			jitter := time.Duration(rand.Intn(1000)) * time.Millisecond //nolint:gosec // G404: jitter, not security
			time.Sleep(500*time.Millisecond + jitter)
		}
		slog.Error("goroutine exceeded max restarts, giving up", "where", name)
		if h != nil && h.server != nil {
			h.server.Broadcast(ipc.EventCriticalError, ipc.CriticalErrorPayload{
				Where:  name,
				Detail: "exceeded restart budget; last panic: " + lastPanic,
			})
		}
	}()
}

// shutdownGrace is the window the helper waits after a GUI disconnect before
// terminating itself. Short enough to prevent orphan processes, long enough to
// tolerate a normal GUI restart.
const shutdownGrace = 10 * time.Second

// startupGrace is the window a freshly-started helper waits for its FIRST
// GUI connection before terminating itself. Covers the orphan case where
// the spawning GUI died while the UAC/authorization prompt was still
// pending — consent then launches a helper no GUI will ever connect to
// (Windows login autostart: UAC shows, GUI times out and exits, helper
// lingers in Task Manager with no tray). Much longer than shutdownGrace
// because a legitimate first connect can be delayed by boot-time disk
// contention or a user who answers the prompt slowly, and the arming
// happens before crash recovery has restored any tunnel.
const startupGrace = 60 * time.Second

// Helper holds the helper process state.
type Helper struct {
	server   *ipc.Server
	manager  *tunnel.Manager
	firewall firewall.FirewallManager
	monitor  *reconnect.Monitor

	// addrConflictMu guards conflictPaused: tunnels whose automation is
	// paused on an unresolved address conflict (another adapter holds their
	// Address), keyed by tunnel name and holding the EventAddressConflict
	// payload so a GUI that starts later can pull what still awaits a
	// decision. See conflict_pause.go.
	addrConflictMu sync.Mutex
	conflictPaused map[string]ipc.AddressConflictPayload

	// connectMu serializes Connect/Disconnect calls. Without this, two
	// concurrent GUI connections could race on activeCfg, with the loser's
	// rollback overwriting the winner's config.
	connectMu sync.Mutex

	// logLevel is the runtime-mutable slog level. Helper.SetLogLevel (and
	// the Settings UI) writes to this; the broadcast handler reads it for
	// every record. Info by default.
	logLevel *slog.LevelVar

	mu         sync.Mutex
	activeCfgs map[string]*domain.WireGuardConfig // cached for reconnect, keyed by tunnel name

	// dnsPathOwner is the connected tunnel currently enforcing the
	// per-tunnel DNS resolve path policy (port 53 dropped everywhere except
	// through its interface). Guarded by mu. Empty when no tunnel holds the
	// role — and then DNS simply behaves as the OS configured it.
	dnsPathOwner string

	// dnsPathWaits holds the decision channel of every connect parked
	// behind another tunnel's DNS resolve path; dnsPathWaived the tunnels
	// whose claim the user waived for the current connect. See
	// internal/helper/dns_path.go.
	dnsPathMu     sync.Mutex
	dnsPathWaits  map[string]chan dnsPathDecision
	dnsPathWaived map[string]bool

	// Firewall state saved during reconnect suspend/resume cycle. Only the
	// per-tunnel DNS resolve path enforcement can be active here since the
	// global kill switch and DNS-protection toggles were removed.
	fwSavedDNSProtection bool
	fwSavedDNSServers    []string // DNS servers to re-enable on resume

	// shutdownTimer is a singleton grace-window timer. When the control
	// connection drops we Reset it; when the GUI reconnects we Stop it. This
	// avoids the previous bug where every disconnect spawned a fresh goroutine
	// and multiple shutdowns could race.
	shutdownTimer *time.Timer

	// latencyByTunnel caches the most recent endpoint round-trip time
	// (in ms) per tunnel name. Updated by latencyLoop every 30s; read by
	// statusDTO on every broadcast tick. Keyed by tunnel name so
	// multi-tunnel setups show per-tunnel latency.
	latencyMu       sync.Mutex
	latencyByTunnel map[string]float64

	// latencyProbeByTunnel records *how* the number above was produced:
	// which address answered and whether anything answered at all. Without
	// it a latency of 0 is ambiguous — it can mean "not measured yet" or
	// "nothing is reachable through this tunnel", and the second one is a
	// genuine health signal the user should see.
	latencyProbeByTunnel map[string]latencyProbe

	// probeInFlight guards measureLatencies against overlapping cycles.
	// The periodic loop owns one caller, but Tunnel.ProbeNow adds a
	// second (user-triggered) one: two concurrent cycles would ping every
	// target twice while the cache only keeps the last result per tunnel,
	// so a request arriving mid-cycle is folded into the running one
	// rather than doubled.
	probeInFlight atomic.Bool

	// wifiMon polls CurrentSSID every 5s. The helper itself evaluates
	// the user's wifi rules on every change so auto-connect /
	// auto-disconnect work whether or not a GUI is running. The
	// EventWifiSSID broadcast is still sent so a live GUI can react
	// (e.g. show a toast).
	wifiMon *wifi.Monitor

	// wifiMu guards autoConnectedBy. The map records "this tunnel
	// was last activated by a wifi rule on this SSID" so a later
	// SSID change can tell auto-managed tunnels apart from manually
	// connected ones and only touch the former.
	wifiMu          sync.Mutex
	autoConnectedBy map[string]string
	// ssidStampGW is the gateway MAC observed when the GUI last reported
	// the SSID. macOS only: the root helper can't read the SSID itself, so
	// if the GUI exits and the machine then moves networks, the reported
	// SSID goes stale with nothing to refresh it. A different CURRENT
	// gateway MAC than this stamp proves the network changed since the
	// report, so evaluation treats the SSID as unknown rather than acting
	// on the old network's name. Guarded by wifiMu.
	ssidStampGW string
	// ssidBlindNotified is the edge detector for EventSSIDUnavailable: the
	// helper broadcasts the "please re-read the SSID" notice once when the
	// first ssid-blind tunnel appears, and clears it only after a later
	// evaluation finds none. Without the edge the 8s settle recheck would
	// re-notify every round and spam the user with toasts. Guarded by wifiMu.
	// ssidBlindNotified 是 EventSSIDUnavailable 的边沿检测器：出现首个
	// ssid-blind 隧道时广播一次“请重读 SSID”通知，直到后续评估发现没有
	// blind 隧道才清除。否则 8s settle 重查会每轮重复通知、刷屏 toast。
	// 由 wifiMu 保护。
	ssidBlindNotified bool

	// reevalMu serialises Automation re-evaluations, as defence in depth:
	// since the eval-mailbox coalescing (automation_eval.go) the loop in
	// automationEvalLoop is the only caller, but the lock keeps any future
	// direct caller from racing a running evaluation on the same tunnel.
	reevalMu sync.Mutex

	// evalRequests is the Automation evaluation mailbox, buffered to
	// exactly one slot (see automation_eval.go). Network triggers (SSID
	// change, route change, poll, post-connect) post into it non-blocking;
	// automationEvalLoop consumes. The single slot IS the coalescing:
	// while a request is pending or an evaluation is running with one
	// queued, further events find the mailbox full and are discarded as
	// stale — the pending evaluation samples a FRESH NetworkContext anyway.
	evalRequests chan struct{}

	// evalReason records the reason string of the most recent eval
	// request, for log lines. Written by requestAutomationEval (any
	// trigger goroutine), read by automationEvalLoop. Guarded by
	// atomic.Value.
	evalReason atomic.Value

	// evalMailboxOnce guards the lazy make of evalRequests (see
	// ensureEvalMailbox). Regression guard: a release shipped with this
	// field never initialised — a nil channel makes every
	// requestAutomationEval hit the select's default (request silently
	// dropped) and leaves automationEvalLoop blocked on its select
	// forever, silently disabling the whole automation engine.
	evalMailboxOnce sync.Once

	// userTunnelStore reads .conf files from the user's home dir
	// (derived from the uid passed at launch). Needed so wifi rules
	// can connect tunnels that aren't already in activeCfgs — i.e.
	// the user has never opened them via the GUI in this session.
	userTunnelStore *storage.TunnelStore
	// userTunnelsDir is the tunnels directory the GUI uses (derived from the
	// owner uid, same path as userTunnelStore). Kept separately so the
	// ownership-repair handler can chown it back to the desktop user without
	// exposing the store's internals.
	// userTunnelsDir 是 GUI 所用的隧道目录（由 owner uid 推导，与
	// userTunnelStore 同一路径）。单独保存，让归属修复处理函数可以把它
	// chown 回桌面用户，而无需暴露 store 内部。
	userTunnelsDir string
	// settingsStore reads the same settings.json the GUI writes. The
	// endpoint-failover tuning (master switch, thresholds, cooldown) is read
	// here on each reconnect so a settings change takes effect on the next
	// dead-link cycle without restarting the privileged helper.
	// settingsStore 读取与 GUI 相同的 settings.json。endpoint 容灾的调参
	// （总开关、阈值、冷却）在每次重连时从这里读取，使设置变更在下一个死链周期
	// 即生效，无需重启特权 helper。
	settingsStore  *storage.SettingsStore
	userAppSupport string

	// logsDir and ownerUID are captured at startup so the
	// RepairLogOwnership RPC handler can re-apply ownership to the user-side
	// log directory on demand, without re-parsing launch arguments.
	logsDir  string
	ownerUID int

	// autoFailMu guards autoConnectBackoff. A tunnel whose automation
	// connect keeps failing (e.g. its address is held by another WireGuard
	// client) must not be re-attempted on every 30s poll: each attempt
	// churns a Wintun adapter, and the resulting churn in the active set is
	// what made the tray re-announce "X connected" every cycle. Failed
	// tunnels back off geometrically; a success, a manual action or a
	// network change clears the entry.
	autoFailMu         sync.Mutex
	autoConnectBackoff map[string]autoConnectBackoff

	// startedAt is when the helper process started. It bounds the
	// post-connect rule re-check to the startup window (see
	// scheduleRuleCheck in automation_rules.go): a tunnel that a GUI restore or
	// crash-recovery path brings up shortly after launch is corrected by
	// the rules within seconds, instead of staying up until the 30s poll.
	startedAt time.Time

	// Sleep-override state (see sleep_refresh.go). sleepRequested is the
	// user's persisted master switch; sleepActive is what the OS is actually
	// doing right now. They differ while no tunnel is connected: the request
	// is remembered but the override is released, so an idle laptop with no
	// tunnel up is never held awake by this app. Guarded by sleepMu because
	// the reconcile loop and the IPC handler touch it from different
	// goroutines.
	sleepMu        sync.Mutex
	sleepRequested bool
	sleepActive    bool

	done        chan struct{}
	cleanupOnce sync.Once
}

// Run starts the helper listening on addr. Blocks until shutdown.
// ownerUID: UID to chown socket to (Unix only, use -1 on Windows).
// ownerSID: spawning user's SID (Windows only, "" on Unix) — scopes the
// pipe ACL and per-connection peer checks to that user (issue #20).
// dataDir: persistent data dir for crash recovery state.
// logsDir: optional directory for daily helper log files
// (helper-YYYY-MM-DD.log). Empty disables file logging.
func Run(addr string, ownerUID int, ownerSID, dataDir, logsDir string) error {
	// wireguard-go allocates sizeable per-Device transient buffer pools. With
	// the runtime default GOGC=100, repeated connect/disconnect on a long-lived
	// helper retained hundreds of MiB of reclaimable heap before GC caught up
	// (30 cycles on linux/arm64: ~118 MiB -> ~283 MiB). GOGC=50 kept the same
	// workload near ~100 MiB with a modest CPU increase (~2.14s -> ~2.34s),
	// while GOGC=20 bought little more memory at a much higher CPU cost.
	// Respect an explicit administrator-provided GOGC override.
	if _, explicitlyConfigured := os.LookupEnv("GOGC"); !explicitlyConfigured {
		previousGCPercent := debug.SetGCPercent(50)
		defer debug.SetGCPercent(previousGCPercent)
	}

	listener, err := ipc.Listen(addr, ownerUID, ownerSID)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	manager := tunnel.NewManager(dataDir)
	fw := firewall.NewPlatformFirewall()
	// Wire the always-on endpoint loop protection. The firewall
	// satisfies tunnel.EndpointProtector trivially on every platform —
	// macOS/Linux return nil from their no-op implementations and the
	// Windows path installs the WFP BLOCK filters described in
	// internal/firewall/endpoint_protection_windows.go.
	manager.SetEndpointProtector(fw)

	h := &Helper{
		server:             ipc.NewServer(listener, ownerUID).WithOwnerSID(ownerSID),
		manager:            manager,
		firewall:           fw,
		activeCfgs:         make(map[string]*domain.WireGuardConfig),
		latencyByTunnel:    make(map[string]float64),
		autoConnectedBy:    make(map[string]string),
		autoConnectBackoff: make(map[string]autoConnectBackoff),
		logLevel:           new(slog.LevelVar), // defaults to Info
		done:               make(chan struct{}),
		startedAt:          time.Now(),
	}

	// The eval mailbox MUST exist before anything can post into it (the
	// startup evaluation fires seconds after Run begins). ensureEvalMailbox
	// is also called by requestAutomationEval, so even a future refactor
	// that drops this line degrades to "mailbox created on first use"
	// instead of a silently dead engine.
	h.ensureEvalMailbox()

	// Pinned-egress loss reporter: when a tunnel's manually pinned
	// physical interface disappears, tell the GUI so it can raise the
	// resolution dialog (keep waiting / switch to auto / re-pick). The
	// tunnel STAYS pinned — this hook never reroutes on its own.
	manager.SetEgressLostHook(func(tunnelName, ifName string, ifIndex int, reason string) {
		h.server.Broadcast(ipc.EventEgressInterfaceLost, ipc.EgressInterfaceLostPayload{
			Tunnel:   tunnelName,
			IfIndex:  ifIndex,
			IfName:   ifName,
			LostUnix: time.Now().Unix(),
			Reason:   reason,
		})
	})

	// Derive the user's Application Support dir from the uid the
	// LaunchDaemon plist passed in (`--uid=501` typically). Helper
	// runs as root, so os.UserHomeDir() returns /var/root — useless.
	// On platforms we haven't wired up (linux/windows), this returns
	// empty and the wifi-rules helper-side path stays a no-op.
	if appSupport, err := deriveUserAppSupport(ownerUID); err == nil && appSupport != "" {
		h.userAppSupport = appSupport
		h.userTunnelsDir = filepath.Join(appSupport, "tunnels")
		h.userTunnelStore = storage.NewTunnelStore(h.userTunnelsDir)
		h.settingsStore = storage.NewSettingsStore(appSupport)
		// Repair tunnel-file ownership at startup: saves written by an
		// earlier helper version could be root-owned (the GUI then can't
		// read them and the tunnels vanish from its list). Best-effort —
		// a failure only delays the repair to the GUI's explicit request.
		// 启动时修复隧道文件属主：更早版本 helper 写出的文件可能是 root
		// 属主（GUI 读不了，隧道从列表消失）。尽力而为——失败只会把修复
		// 推迟到 GUI 显式请求时。
		if err := repairTunnelsDir(h.userTunnelsDir, ownerUID); err != nil {
			slog.Warn("tunnel ownership repair at startup failed", "dir", h.userTunnelsDir, "error", err)
		}
	}

	// Create/repair the user-owned log dir BEFORE the daily handler first
	// touches it, so a boot-time helper spawn cannot leave the GUI's log
	// directory root-owned. Best-effort: failure only downgrades file
	// logging, never helper startup.
	h.logsDir = logsDir
	h.ownerUID = ownerUID
	var logsDirErr error
	if logsDir != "" {
		logsDirErr = prepareLogsDir(logsDir, ownerUID)
	}

	// Install the broadcast slog handler BEFORE the first log call so
	// everything that follows (crash recovery notices, manager init,
	// handler registration) gets piped to subscribed GUIs.
	slog.SetDefault(slog.New(newBroadcastHandler(h.logLevel, logsDir, func() func(string, interface{}) {
		if h.server == nil {
			return nil
		}
		return h.server.Broadcast
	})))
	if logsDirErr != nil {
		slog.Warn("helper log directory not ready", "dir", logsDir, "error", logsDirErr)
	}

	// Crash recovery (now logs via broadcast handler). Pass the helper's
	// own firewall instance so cleanup reuses its in-memory state
	// instead of constructing a fresh one inside the tunnel package
	// (which previously decoupled the cleanup from the helper's view).
	if recovered := tunnel.RecoverFromCrash(dataDir, fw); len(recovered) > 0 {
		slog.Warn("recovered from previous crash", "tunnels", recovered)
	}

	// Firewall crash recovery — restores OS-level firewall state (e.g. macOS
	// pf enabled/disabled) that the previous helper persisted to disk before
	// dying. Must run BEFORE any tunnel rebrings rules up, otherwise the new
	// rules would mask whatever stale state the crashed helper left behind.
	// No-op on Linux/Windows (their firewall implementations don't persist
	// state across crashes).
	if recovered := fw.RecoverFromCrash(); recovered {
		slog.Warn("recovered firewall state from previous crash")
	}

	// Startup address-conflict self-check: a tunnel Address already held by
	// some other adapter means another WireGuard client is running the same
	// tunnel, and every connect attempt will die at the assign-address step
	// with "The object already exists." Each conflict pauses that tunnel's
	// automation and raises the GUI dialog until the user decides — turning
	// a per-30s mystery-failure loop into one actionable prompt. Read-only;
	// never blocks startup.
	h.goSafe("addr-conflict-check", h.checkAddressConflicts)

	// Reconnect monitor — uses cached config
	h.monitor = reconnect.NewMonitor(manager, h.reconnectFn, h.onReconnectState, reconnect.DefaultConfig())
	h.monitor.SetFirewallCallbacks(h.suspendFirewall, h.resumeFirewall)
	// The session monitor (Windows) self-heals dead tunnels on display-on /
	// unlock. It is gated on the HealthCheck master switch (read live by the
	// monitor) plus the same "leave it alone" resolver the automation engine
	// uses — see the comment below. No per-tunnel keep-alive predicate is
	// installed: the former "keep connection on idle" switch was merged into
	// HealthCheck (its old settings key is ignored on load).
	// Feed the reconnect monitor the same "leave it alone" resolver the
	// automation engine uses. This makes the dead-connection monitor honor a
	// "stop automation" decision — manual stop must override every automated
	// reconnect path (see #2/#103) — and a tunnel paused on an unresolved
	// address conflict, which no engine path may touch until the user decides.
	h.monitor.SetAutomationDisabledPredicate(h.automationBlockedForReconnect)
	h.monitor.Start()
	// Dynamic endpoint-switch loop: for tunnels that opted into proactive
	// switching, periodically re-evaluate candidates and reconnect when the
	// improvement rule holds. Exits with h.done during cleanup.
	// 动态 endpoint 切换循环：对选择了主动切换的隧道周期重评估候选，
	// 改进规则成立时触发重连。cleanup 关闭 h.done 时退出。
	h.goSafe("endpoint-dynamic", h.endpointDynamicLoop)

	// Register RPC handlers
	h.registerHandlers()

	// Grace-window shutdown on GUI disconnect. This applies to EVERY launch
	// mode, LaunchDaemon included: a running GUI is the user's statement of
	// intent that WireGuide should be active, so a helper with no GUI (and
	// no active tunnel) has no reason to exist. The LaunchDaemon plist sets
	// RunAtLoad=false precisely so the boot path never produces an
	// invisible root helper; this guard is the runtime half of the same
	// rule, covering the case where the GUI dies without a clean Shutdown.
	//
	// Users who want WireGuide up from boot enable auto_start, which
	// installs the GUI LaunchAgent — the GUI then spawns the helper on the
	// normal path.
	h.server.OnConnect(h.cancelShutdownTimer)
	h.server.OnDisconnect(h.startShutdownTimer)
	// Arm the startup grace window now: a helper that never receives
	// a GUI connection must not run forever (see startupGrace). The
	// first OnConnect cancels it; the fire-time active-tunnel check
	// keeps a crash-recovered tunnel alive even with no GUI.
	h.armShutdownTimer(startupGrace, "startup, no GUI connected yet")

	// Start event emitter (diff loop)
	h.goSafe("eventLoop", h.eventLoop)

	// Start endpoint latency probe loop. Runs at a slow tick (~30s) so
	// it doesn't add measurable load; ICMP pings are blocking and the
	// goroutine is supervised by goSafe like every other long-running
	// helper background task.
	h.goSafe("latencyLoop", h.latencyLoop)

	// Start the Automation evaluation loop. It is the single consumer of
	// the eval mailbox: every trigger (SSID change, route change, poll,
	// post-connect, startup) posts a coalesced request, and only this
	// goroutine calls reevaluateAutomation. Start it BEFORE the Wi-Fi
	// monitor and the network-change subscription so nothing they post
	// queues unattended.
	h.goSafe("automationEvalLoop", h.automationEvalLoop)

	// Reconcile the OS sleep override with connection state. Deliberately
	// NOT tied to a GUI subscription: the helper is the long-lived
	// privileged daemon, so a background tunnel must still hold the machine
	// awake when the GUI is closed. See sleep_refresh.go.
	h.goSafe("sleepPreventionLoop", h.sleepPreventionLoop)

	// Start Wi-Fi SSID monitor. On change we broadcast the event for
	// any GUI listener AND post an Automation re-evaluation request so
	// auto-connect / auto-disconnect keep working when the GUI is
	// closed.
	h.wifiMon = wifi.NewMonitor(func(oldSSID, newSSID string) {
		h.server.Broadcast(ipc.EventWifiSSID, ipc.WifiSSIDPayload{
			OldSSID: oldSSID,
			NewSSID: newSSID,
		})
		h.handleSSIDChange(oldSSID, newSSID)
	})
	h.wifiMon.Start()

	// Restore persisted helper-side settings so a helper restart (crash,
	// LaunchDaemon KeepAlive, reboot, upgrade) doesn't silently drop what
	// the user enabled. The GUI only pushes these when the user TOGGLES
	// them in Settings (plus log level once at GUI startup), so without
	// this a freshly-restarted headless helper ran with defaults — health
	// check off, pin-interface off, log level Info — regardless of
	// config.json. The per-tunnel DNS resolve path enforcement is deliberately
	// NOT auto-applied here: it is a firewall state transition tied to the
	// connect path of a specific tunnel (see applyPostConnectFirewall), so
	// there is nothing to apply until that tunnel is up.
	if settings, err := h.loadUserSettings(); err == nil {
		h.monitor.SetHealthCheck(settings.HealthCheck)
		if settings.PinInterface {
			if err := h.manager.SetPinInterface(true); err != nil {
				slog.Warn("restore pin-interface failed", "error", err)
			}
		}
		if settings.LogLevel != "" {
			h.logLevel.Set(parseLevel(settings.LogLevel))
		}
		// Remember the master switch, then let the reconcile loop decide
		// whether to actually engage: the override is only held while a
		// tunnel is really connected. If a crash-recovery restore already
		// brought a tunnel up, the first refresh engages it immediately.
		h.sleepMu.Lock()
		h.sleepRequested = settings.PreventSystemSleep
		h.sleepMu.Unlock()
		h.refreshSystemSleepPrevention()
		slog.Info("restored persisted helper settings",
			"health_check", settings.HealthCheck,
			"pin_interface", settings.PinInterface,
			"log_level", settings.LogLevel)
	}

	// Re-evaluate rules once on startup. The autoConnectedBy map is
	// in-memory only, so a helper crash + LaunchDaemon restart loses
	// the "this tunnel was rule-managed" markers. Without this synthetic
	// re-eval, a tunnel recovered from crash on a SSID with no rule
	// stays up indefinitely until the user manually disconnects.
	// Running it here, after wifiMon starts, also handles the boot
	// case where the helper starts before the Wi-Fi has joined.
	h.goSafe("ssidStartupRule", func() {
		// Brief delay to let the network stack settle and crash
		// recovery finish — racing handleSSIDChange against an
		// in-flight RecoverFromCrash would corrupt activeCfgs.
		select {
		case <-h.done:
			return
		case <-time.After(3 * time.Second):
		}
		// Re-check shutdown after the sleep — `cleanup()` running
		// concurrently calls h.manager.DisconnectAll(), and we'd
		// otherwise race handleSSIDChange's manager.Connect against
		// a torn-down manager.
		select {
		case <-h.done:
			return
		default:
		}
		// Use the helper's known SSID (reported by the GUI on macOS 14+,
		// polled elsewhere) rather than a direct read.
		//
		// We deliberately DO post an evaluation at startup even when the
		// network is not identified yet — but acting on it is the
		// engine's call (see reevaluateAutomation): an unidentified
		// network (no SSID and no physical addresses) means no condition
		// can be judged, so that evaluation is a no-op and the decision
		// happens on the NEXT trigger (SSID report, route-change event,
		// poll) once the network is known. That keeps every decision
		// condition-judged while still making a Default State of
		// "connect" take effect at autostart, seconds after login.
		ssid := ""
		if h.wifiMon != nil {
			ssid = h.wifiMon.LastSSID()
		}
		if ssid == "" {
			slog.Info("startup rule re-evaluation (network not identified yet — deferring decision to the next trigger)")
		} else {
			slog.Info("startup rule re-evaluation", "ssid", ssid)
		}
		h.requestAutomationEval(evalReasonStartup)
	})

	// Hybrid subnet-rule trigger. Subnet-based Automation conditions must
	// re-evaluate when the physical network changes even if the SSID
	// doesn't (Ethernet plug/unplug, DHCP subnet change):
	//   - macOS: subscribe to the existing route-change monitor — instant,
	//     event-driven, ~zero added cost (no-op on other platforms).
	//   - Windows/Linux: a 30s poll as the universal safety net, since
	//     they have no process-wide network-change monitor yet.
	// SSID-based rules keep firing instantly via the Wi-Fi monitor above.
	network.SubscribeNetworkChange("automation", func() {
		h.requestAutomationEval("network-change")
	})
	if runtime.GOOS != "darwin" {
		h.goSafe("automationPoll", func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-h.done:
					return
				case <-ticker.C:
					h.requestAutomationEval("poll")
				}
			}
		})
	}

	// Top-level panic recovery for the Serve loop itself. If Accept or any
	// per-conn handler panics unrecovered, we at least want a stack trace.
	defer func() {
		if r := recover(); r != nil {
			slog.Error("helper Run panic",
				"panic", fmt.Sprintf("%v", r),
				"stack", string(debug.Stack()))
		}
	}()

	slog.Info("helper listening", "addr", addr, "pid", "daemon")

	// Serve (blocks until shutdown)
	err = h.server.Serve()
	h.cleanup()
	return err
}

// reconnectFn is the callback passed to reconnect.Monitor. When name is
// non-empty, it reconnects only that specific tunnel. When name is empty
// (legacy sleep/wake path), it reconnects the cached tunnels. Both paths
// consult reconnectPolicyBlocked first: the monitor restores connections,
// the automation engine decides them — a restore must never contradict a
// policy.
// The connectMu is held during Connect to prevent races with concurrent
// GUI connect/disconnect calls.
//
// The ctx is checked at every boundary where we can still short-circuit
// (before grabbing connectMu, between per-tunnel Connects in the legacy
// path). Manager.Connect itself is not ctx-aware today — once we enter it
// the helper is committed to that attempt up to Connect's internal
// timeouts. This still lets monitor.Stop() exit quickly in the common
// case where cancellation lands before Connect starts.
func (h *Helper) reconnectFn(ctx context.Context, name string) error {
	h.mu.Lock()
	cfgs := h.copyActiveCfgs()
	h.mu.Unlock()

	if name != "" {
		cfg, ok := cfgs[name]
		if !ok {
			return fmt.Errorf("no cached config for tunnel %q", name)
		}
		// Policy gate: a stale-handshake detection on this tunnel must not
		// connect it against its automation rules (the IP-reconfig flap
		// case). Refusals are a decision, not a transport failure, so we
		// return the sentinel ErrReconnectBlocked rather than nil: the
		// monitor logs it as a deliberate skip and stops this attempt
		// without arming backoff (the 30s health loop re-evaluates next
		// tick), instead of the old behaviour of returning nil and being
		// mislabelled "reconnected successfully".
		// 策略闸门：本隧道的失活握手检测不得违反其自动化规则重连。拒绝是决策而非
		// 传输失败，故返回哨兵 ErrReconnectBlocked 而非 nil——监视器将其记为有意
		// 跳过并停止本次尝试（不启动退避，30 秒健康循环下一拍重评），而非旧行为
		// 返回 nil 被误标为「reconnected successfully」。
		if h.reconnectPolicyBlocked(name) {
			return reconnect.ErrReconnectBlocked
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("reconnect %q cancelled before Connect: %w", name, err)
		}
		// Endpoint failover: the link is being rebuilt anyway, so this is
		// the one moment where moving to another candidate costs nothing.
		// No-op unless the tunnel opted in.
		// Endpoint failover：反正这条链路要重建，此刻换到另一个候选是零成本的。
		// 未启用的隧道不会发生任何事。
		h.maybeSwitchEndpoint(name, cfg)
		h.connectMu.Lock()
		err := h.manager.ConnectWithContext(ctx, cfg)
		h.connectMu.Unlock()
		if err != nil {
			var acErr *network.AddressConflictError
			if errors.As(err, &acErr) {
				// Same rule as the automation path: an address held by
				// another adapter will keep being held; park the tunnel on a
				// user decision instead of letting the monitor hammer it.
				h.pauseForAddressConflict(name, acErr.Address, acErr.Holder, "down")
			}
			return err
		}
		return nil
	}

	// Legacy path: reconnect all tunnels. "All" means all the monitor is
	// allowed to touch: every tunnel still passes the same policy gate the
	// named path gets. This path used to reconnect every cached tunnel
	// blind, so a network flap (an IP reconfig briefly dropping en0 was the
	// reported case) could connect a tunnel whose rules say disconnect —
	// outrunning the engine, which had already decided to tear it down.
	if len(cfgs) == 0 {
		return fmt.Errorf("no cached config for reconnect")
	}
	var lastErr error
	for _, cfg := range cfgs {
		if h.reconnectPolicyBlocked(cfg.Name) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("reconnect-all cancelled mid-loop: %w", err)
		}
		h.maybeSwitchEndpoint(cfg.Name, cfg)
		h.connectMu.Lock()
		err := h.manager.ConnectWithContext(ctx, cfg)
		h.connectMu.Unlock()
		if err != nil {
			lastErr = err
			var acErr *network.AddressConflictError
			if errors.As(err, &acErr) {
				h.pauseForAddressConflict(cfg.Name, acErr.Address, acErr.Holder, "down")
			}
		}
	}
	return lastErr
}

// copyActiveCfgs returns a shallow copy of the active configs map.
// Caller MUST hold h.mu.
func (h *Helper) copyActiveCfgs() map[string]*domain.WireGuardConfig {
	cp := make(map[string]*domain.WireGuardConfig, len(h.activeCfgs))
	for k, v := range h.activeCfgs {
		cp[k] = v
	}
	return cp
}

// onReconnectState forwards reconnection state changes to any subscribed GUI.
func (h *Helper) onReconnectState(state reconnect.State) {
	h.server.Broadcast(ipc.EventReconnect, ipc.ReconnectStateDTO{
		Reconnecting: state.Reconnecting,
		Attempt:      state.Attempt,
		MaxAttempts:  state.MaxAttempts,
		NextRetry:    state.NextRetry,
	})
}

// startShutdownTimer begins (or re-begins) the grace-window countdown. Called
// when the GUI's control connection drops.
//
// CRITICAL DESIGN: wg-quick never shuts down while a tunnel is active. Our
// helper must follow the same principle. If a tunnel is connected, we do NOT
// start the shutdown timer — the helper stays alive indefinitely, just like
// wg-quick's monitor_daemon. The timer only applies when there is no active
// tunnel (i.e., the user disconnected and then closed the GUI).
func (h *Helper) startShutdownTimer() {
	h.armShutdownTimer(shutdownGrace, "GUI disconnected")
}

// armShutdownTimer is the shared countdown behind startShutdownTimer (GUI
// disconnect) and the startup grace window (never-connected helper). The
// active-tunnel guard applies to both: an active tunnel always keeps the
// helper alive.
func (h *Helper) armShutdownTimer(grace time.Duration, reason string) {
	active := ""
	if h.manager != nil {
		active = h.manager.ActiveTunnel()
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if active != "" {
		slog.Info("tunnel is active — helper stays alive (wg-quick semantics)",
			"reason", reason, "active_tunnel", active)
		// A previously armed window (e.g. the startup grace) is obsolete
		// now that a tunnel is up — stop it rather than leaving it to fire
		// into a transient not-connected instant later.
		if h.shutdownTimer != nil {
			h.shutdownTimer.Stop()
			h.shutdownTimer = nil
		}
		return
	}

	slog.Info("no active tunnel — starting shutdown grace window",
		"reason", reason, "grace", grace)
	if h.shutdownTimer != nil {
		h.shutdownTimer.Stop()
	}
	var t *time.Timer
	t = time.AfterFunc(grace, func() {
		// Timer.Stop() cannot cancel a callback that has already started,
		// so re-check under the lock that we are still the current timer —
		// otherwise a cancel racing with the fire still shuts the helper
		// down right after a GUI attached.
		h.mu.Lock()
		current := h.shutdownTimer
		h.mu.Unlock()
		if current != t {
			return
		}
		// Double-check at fire time: a tunnel may have been activated between
		// timer start and fire (e.g., reconnect monitor brought it back up).
		if h.manager != nil {
			if tn := h.manager.ActiveTunnel(); tn != "" {
				slog.Info("shutdown timer fired but tunnel is now active — aborting shutdown",
					"active_tunnel", tn)
				return
			}
		}
		slog.Info("no reconnect within grace window, shutting down")
		h.shutdown()
	})
	h.shutdownTimer = t
}

// maybeArmShutdownAfterTeardown re-arms the grace window after a tunnel
// teardown that may have dropped the active count to zero. Transient CLI
// clients (`ctl disconnect`, wifi-rule evaluation) never fire the server's
// OnDisconnect, so without this a helper whose GUI already quit — kept alive
// only by its active tunnel — would lose that tunnel and then live forever:
// no GUI, no tunnel, no timer. armShutdownTimer's own active-tunnel guard
// makes this a no-op while any tunnel is still up, and a GUI that IS attached
// keeps its normal lifecycle (its later disconnect arms the window).
func (h *Helper) maybeArmShutdownAfterTeardown(reason string) {
	if h.server.HasControlConn() {
		return
	}
	h.armShutdownTimer(shutdownGrace, reason)
}

// cancelShutdownTimer aborts a pending grace-window shutdown. Called when the
// GUI reconnects before the timer fires.
func (h *Helper) cancelShutdownTimer() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.shutdownTimer != nil {
		if h.shutdownTimer.Stop() {
			slog.Info("GUI reconnected within grace window, shutdown cancelled")
		}
		h.shutdownTimer = nil
	}
}

// shutdown initiates a clean exit of the helper process. It does NOT call
// cleanup() directly — instead, it closes the IPC server which causes
// h.server.Serve() (blocked in Run()) to return. Run() then invokes
// h.cleanup() on the deferred path, which DisconnectAll-s tunnels and tears
// down the firewall, and Run() returns to main() which exits the process.
//
// Exit code 0 matters here: the LaunchDaemon plist's KeepAlive is configured
// with SuccessfulExit=false, so launchd respawns only on crash. A successful
// exit driven by this function will NOT restart the daemon — which is what
// the user expects when they click "Quit" in the tray.
func (h *Helper) shutdown() {
	h.server.Shutdown()
}

// suspendFirewall saves the current firewall state and disables all firewall
// rules. Called by the reconnect monitor before Disconnect so that old pf rules
// referencing the previous utun interface name don't block the new connection.
func (h *Helper) suspendFirewall() error {
	dnsEnabled := h.firewall.IsDNSProtectionEnabled()

	h.mu.Lock()
	h.fwSavedDNSProtection = dnsEnabled
	h.fwSavedDNSServers = nil
	// DNS servers are stored from any active config's Interface.DNS
	for _, cfg := range h.activeCfgs {
		if len(cfg.Interface.DNS) > 0 {
			h.fwSavedDNSServers = cfg.Interface.DNS
			break
		}
	}
	h.mu.Unlock()

	if !dnsEnabled {
		slog.Debug("suspendFirewall: no firewall rules active, nothing to suspend")
		return nil
	}

	slog.Info("suspending firewall rules for reconnect", "dns_protection", dnsEnabled)
	if err := h.firewall.DisableDNSProtection(); err != nil {
		return fmt.Errorf("suspendFirewall: disable DNS protection: %w", err)
	}
	return nil
}

// resumeFirewall re-enables firewall rules that were active before the
// reconnect suspend. It reads the NEW interface name from the tunnel manager
// so the pf rules match the newly created utun interface.
func (h *Helper) resumeFirewall() error {
	h.mu.Lock()
	restoreDNS := h.fwSavedDNSProtection
	savedDNSServers := h.fwSavedDNSServers
	// Clear saved state so a second resume is a no-op.
	h.fwSavedDNSProtection = false
	h.fwSavedDNSServers = nil
	h.mu.Unlock()

	if !restoreDNS {
		slog.Debug("resumeFirewall: no firewall rules to restore")
		return nil
	}

	status := h.manager.Status()
	ifaceName := ""
	if status != nil {
		ifaceName = status.InterfaceName
	}

	slog.Info("resuming firewall rules after reconnect",
		"dns_protection", restoreDNS, "new_interface", ifaceName)

	if ifaceName == "" {
		slog.Warn("resumeFirewall: no interface name available, cannot re-enable DNS protection")
		return nil
	}
	if len(savedDNSServers) == 0 {
		slog.Warn("resumeFirewall: no DNS servers saved, cannot re-enable DNS protection")
		return nil
	}
	if err := h.firewall.EnableDNSProtection(ifaceName, savedDNSServers); err != nil {
		slog.Error("resumeFirewall: failed to re-enable DNS protection", "error", err)
		return fmt.Errorf("resumeFirewall: enable DNS protection: %w", err)
	}
	return nil
}

func (h *Helper) cleanup() {
	h.cleanupOnce.Do(func() {
		slog.Info("helper cleanup starting",
			"connected", h.manager.IsConnected(),
			"call_stack", string(debug.Stack()))
		close(h.done)
		h.mu.Lock()
		t := h.shutdownTimer
		h.shutdownTimer = nil
		h.mu.Unlock()
		if t != nil {
			t.Stop()
		}
		if h.wifiMon != nil {
			h.wifiMon.Stop()
		}
		network.UnsubscribeNetworkChange("automation")
		h.monitor.Stop()
		// Tear down tunnels BEFORE removing pf / DNS resolve path rules.
		// Doing it the other way around — flushing pf first — leaves
		// a small but real window where the user's traffic flows
		// over the underlying network unprotected while utun*
		// devices are being closed (DisconnectAll can take seconds
		// per tunnel as wireguard-go drains).
		if h.manager.IsConnected() {
			h.manager.DisconnectAll()
		}
		h.firewall.Cleanup()
		slog.Info("helper shutdown complete")
	})
}
