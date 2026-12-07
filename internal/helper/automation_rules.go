package helper

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/imonior/wireguide-plus/internal/ipc"
	"github.com/imonior/wireguide-plus/internal/network"
	"github.com/imonior/wireguide-plus/internal/storage"
	"github.com/imonior/wireguide-plus/internal/wifi"
)

// loadUserSettings reads the user's settings.json directly. Reading
// fresh on every SSID transition (instead of caching + IPC sync from
// the GUI) means rule edits made in Settings take effect on the next
// network change without any explicit push, and there's no "in-memory
// state diverged from disk" failure mode.
func (h *Helper) loadUserSettings() (*storage.Settings, error) {
	if h.userAppSupport == "" {
		return nil, fmt.Errorf("user app-support dir not derived")
	}
	path := filepath.Join(h.userAppSupport, "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return storage.DefaultSettings(), nil
		}
		return nil, err
	}
	s := storage.DefaultSettings()
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

// loadTunnelBinding reads the per-tunnel physical-egress binding from the
// meta sidecar in the user dir (the helper keeps no TunnelStore). Returns
// (0, "") when absent or unreadable — every failure mode means "auto", the
// conservative default. Mirrors the authoritative-check pattern of
// loadUserSettings so CLI/automation connects get the same binding as
// GUI-initiated ones.
func (h *Helper) loadTunnelBinding(name string) (int, string) {
	if h.userAppSupport == "" {
		return 0, ""
	}
	if err := storage.ValidateTunnelName(name); err != nil {
		return 0, ""
	}
	path := filepath.Join(h.userAppSupport, "tunnels", name+".meta.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, ""
	}
	var meta struct {
		BindIfIndex int    `json:"bind_if_index"`
		BindIfName  string `json:"bind_if_name"`
	}
	if json.Unmarshal(data, &meta) != nil {
		return 0, ""
	}
	return meta.BindIfIndex, meta.BindIfName
}

// ssidReportStale reports whether a GUI-reported SSID must be discarded because
// the network changed after that report. A live GUI is the authoritative SSID
// source: its CoreWLAN monitor is event-driven and does not re-report an
// unchanged SSID when the gateway changes, so a gateway mismatch there is not
// evidence of staleness — treating it as such is what made explicit SSID rules
// look unknown and blocked their Default State. The gateway stamp is only a
// fallback for a headless helper, where nobody can refresh the reported name
// after the GUI exits and the machine moves networks.
// 判断是否需要因为网络在 GUI 上报 SSID 之后发生变化而丢弃该 SSID。
// GUI 在线时它是 SSID 的权威来源：CoreWLAN 事件监听只在 SSID 真正变化时上报，
// 网关变化但 SSID 未变时不会重报，因此此时网关不一致不能证明 SSID 过期；
// 误判会令显式 SSID 规则变成“未知”，进而挡住 Default State。网关戳记只用于
// 无 GUI 的回退场景：GUI 退出后若换了网络，没有人能刷新上报的 SSID。
func ssidReportStale(stampGW, currentGW string, guiAttached bool) bool {
	return !guiAttached && stampGW != "" && currentGW != "" && stampGW != currentGW
}

// ssidBlind reports whether a tunnel's policy is UNDECIDABLE this round: the
// rule set conditions on the SSID while the SSID is missing despite a live
// Wi-Fi uplink (see NetworkContext.SSIDUndecidable). This is DATA MISSING,
// not "SSID does not match" — evaluating anyway let a same-SSID static→DHCP
// switch misconnect a tunnel: the ssid-conditioned disconnect rules could not
// match an empty SSID, so the Default State of "connect" won the round.
// Fail closed: take no action until the SSID is known again. A wired-only
// machine has no active Wi-Fi interface, so an empty SSID is a true fact and
// never blinds; a subnet/time/gateway-only rule set never blinds either.
// ssidBlind 表示某隧道本轮策略是否“不可判”：规则依赖 SSID，但有 WiFi 链路时
// SSID 缺失（见 NetworkContext.SSIDUndecidable）。这是“数据缺失”，不是
// “SSID 不匹配”——照常求值会让同名网络静态→DHCP 切换误连隧道：条件断开
// 规则匹配不上空 SSID，default=connect 因此胜出。此时 fail-closed，等 SSID
// 已知再动作。纯有线机器没有活跃 WiFi 接口，空 SSID 是真实事实、不触发
// blind；只含子网/时间/网关条件的规则集也不会触发。
func ssidBlind(rules []wifi.Rule, ctx wifi.NetworkContext) bool {
	return ctx.SSIDUndecidable() && wifi.RulesReferenceSSID(rules)
}

// currentNetworkContext builds the NetworkContext automation rules are
// evaluated against — the single source for both the live engine
// (reevaluateAutomation) and the read-only preview, so `wireguideplus ctl
// automation` always shows exactly what the engine would act on.
//
// SSID staleness: on macOS the SSID only arrives via GUI reports (the
// root helper can't read it). If the GUI has exited and the machine then
// moved networks, that value is stale; a gateway MAC different from the
// one stamped at report time proves it, so the headless helper treats the
// SSID as unknown. While a GUI is attached, its report stays authoritative
// even across a gateway change — the GUI is the source that would refresh
// the SSID, so overwriting its live value with an empty string is what
// makes matching rules look blind and blocks the Default State. An empty
// stamp (no report yet, or gateway unknown at report time) never invalidates.
// SSID 过期判定：macOS 上 SSID 只能由 GUI 上报（root helper 自身读不到）。
// GUI 退出后若机器换了网络，上报值就过期了；网关 MAC 与上报时戳记不同即可
// 证明这一点，所以无 GUI 的 helper 会把 SSID 当作未知。GUI 在线时其上报值
// 始终是权威的，网关变化也不应清空它——GUI 本身就是刷新 SSID 的来源，
// 用空串覆盖反而会把本应匹配的规则误判为条件不成立。
// 空戳记（尚未上报，或上报时网关未知）永不触发过期。
func (h *Helper) currentNetworkContext() wifi.NetworkContext {
	ssid := ""
	if h.wifiMon != nil {
		ssid = h.wifiMon.LastSSID()
	}
	gw := wifi.GatewayMAC()
	if ssid != "" && gw != "" {
		h.wifiMu.Lock()
		stamp := h.ssidStampGW
		h.wifiMu.Unlock()
		guiAttached := h.server != nil && h.server.HasControlConn()
		if ssidReportStale(stamp, gw, guiAttached) {
			slog.Debug("SSID considered stale: gateway changed since GUI report",
				"ssid", ssid, "stamped_gw", stamp, "current_gw", gw,
				"gui_attached", guiAttached)
			ssid = ""
		}
	}
	return wifi.NetworkContext{
		SSID:        ssid,
		PhysicalIPs: wifi.PhysicalInterfaceIPs(),
		GatewayMAC:  gw,
		GatewayIP:   wifi.GatewayIP(),
		Interfaces:  wifi.PhysicalInterfaces(),
	}
}

// handleSSIDChange is one trigger for Automation re-evaluation: the
// Wi-Fi monitor fires it on every SSID transition. It only posts a
// coalesced request — the decision logic (and the network-context probe)
// lives in reevaluateAutomation, run by automationEvalLoop, which every
// trigger (SSID change, network change, poll, post-connect) shares.
func (h *Helper) handleSSIDChange(oldSSID, newSSID string) {
	h.requestAutomationEval("ssid-change")
}

const (
	// startupRuleCheckWindow is how long after helper start a manual
	// connect gets an immediate rule re-check.
	startupRuleCheckWindow = 60 * time.Second
	// postConnectRuleCheckDelay is how long after a connect we wait before
	// re-evaluating the rules.
	postConnectRuleCheckDelay = 3 * time.Second

	// settleRecheckDelay is how long after an evaluation that acted (or
	// skipped a tunnel as SSID-blind) a follow-up re-evaluation runs. The
	// coalesced engine only re-runs on the next event, and a mid-flap
	// context may never be followed by one: macOS has no 30s poll, and an
	// SSID that returned to its old value fires no transition. The recheck
	// re-samples the context so the engine converges without an event.
	// settleRecheckDelay 是“动作过或跳过 blind 隧道”后 follow-up 重查的间隔。
	settleRecheckDelay = 8 * time.Second

	// evalReasonSettle tags the follow-up recheck. A settle recheck that
	// still finds blind tunnels or acts again schedules no further recheck
	// on purpose: the normal triggers (including the GUI SSID re-report)
	// remain the safety net and a self-perpetuating 8s timer would replace
	// the quiet fail-closed skip with a steady evaluation loop.
	evalReasonSettle = "settle-recheck"

	// evalReasonStartup tags the one-shot evaluation the helper runs
	// shortly after start (login / boot / LaunchDaemon restart). It is a
	// log label only — startup evaluations obey exactly the same rules as
	// every other trigger, including the unidentified-network skip below.
	evalReasonStartup = "startup"
)

// scheduleRuleCheck re-runs the automation rules shortly after a manual
// (RPC) connect made during the helper's startup window. The startup
// evaluation already decides each tunnel's intended state from the rules;
// a connect that arrives afterwards (e.g. a GUI restore of the last
// session) would otherwise stay up until the 30s poll notices and tears
// it down — looking like the app "connects first, then obeys the rules".
// A quick post-connect eval makes the rule decision authoritative within
// a few seconds. Outside the startup window a deliberate manual connect
// is left alone and the regular poll remains the fallback.
func (h *Helper) scheduleRuleCheck() {
	if time.Since(h.startedAt) > startupRuleCheckWindow {
		return
	}
	go func() {
		select {
		case <-h.done:
			return
		case <-time.After(postConnectRuleCheckDelay):
		}
		h.requestAutomationEval("post-connect")
	}()
}

// reconcileAction maps an evaluated desired state plus the tunnel's
// actual reality to the ONE action the engine takes:
//
//	"connect"         → bring the tunnel up (rule/default says connect, it
//	                    is down, and the manual-off latch is not set)
//	"disconnect"      → tear the tunnel down (rule/default says disconnect
//	                    and it is up — regardless of who brought it up)
//	"skip-manual-off" → the policy wants connect but the user switched the
//	                    tunnel off by hand; the latch wins until they
//	                    reconnect manually or the app restarts
//	"skip-manual-on"  → the policy wants disconnect but the user switched
//	                    the tunnel on by hand; the latch wins until they
//	                    disconnect manually or the app restarts
//	""                → leave the tunnel alone (policy agrees with reality,
//	                    the tunnel is unmanaged, or a wanted disconnect has
//	                    nothing to tear down)
//
// The two manual latches are mutually exclusive (a tunnel is at most one of
// off/on): manual-off suppresses connect, manual-on suppresses disconnect.
// Pure and side-effect free so the reconcile invariants (idempotency,
// manual-latch supremacy) are testable without a live tunnel manager.
func reconcileAction(state wifi.DesiredState, active, manualOff, manualOn bool) string {
	switch state {
	case wifi.StateConnect:
		if manualOff {
			return "skip-manual-off"
		}
		if !active {
			return "connect"
		}
	case wifi.StateDisconnect:
		if manualOn {
			return "skip-manual-on"
		}
		if active {
			return "disconnect"
		}
	}
	return ""
}

// reevaluateAutomation drives every tunnel that has Automation rules
// toward its desired state for the current network context (SSID +
// physical-interface subnets). This runs entirely inside the helper, so
// rules keep firing whether or not a GUI is alive.
//
// Semantics (issue #12): a rule can connect OR disconnect its tunnel
// regardless of how it was brought up. A tunnel with neither rules nor
// an explicit Default State is never touched; a default-only policy
// always converges on its Default State. On an UNIDENTIFIED network the
// whole evaluation is skipped (see below) — no condition, no action. A
// tunnel whose rules depend on an SSID that is currently unreadable (live
// Wi-Fi uplink, no SSID value) is skipped individually (see ssidBlind) and
// the GUI is asked to re-read it — the Default State never overrides
// conditions the context cannot judge.
//
// Concurrency: triggers must NOT call this directly — they post through
// requestAutomationEval, and automationEvalLoop is the only caller. A
// mid-burst trigger therefore never queues a stale duplicate evaluation;
// the NetworkContext is sampled fresh at the top of each run. reevalMu
// remains as defence-in-depth serialisation.
func (h *Helper) reevaluateAutomation(reason string) {
	h.reevalMu.Lock()
	defer h.reevalMu.Unlock()

	settings, err := h.loadUserSettings()
	if err != nil {
		slog.Debug("automation: cannot load settings", "error", err)
		return
	}
	settings.EnsureAutomation()
	auto := settings.Automation
	// Both maps count: a tunnel with rules has a policy, and so does a
	// tunnel with only a Default State ("always converge to it"). Only a
	// tunnel in NEITHER map is policy-free.
	if auto == nil || (len(auto.PerTunnel) == 0 && len(auto.Defaults) == 0) {
		return
	}

	ctx := h.currentNetworkContext()

	// An UNIDENTIFIED network (no SSID reported AND no physical-interface
	// address yet) means no condition can be judged: SSID rules have
	// nothing to match against, subnet/MAC rules have no interfaces to
	// inspect. Acting anyway would blind-connect tunnels onto a network
	// we haven't seen — then tear them down seconds later when the SSID
	// report arrives — or wrongly tear down a crash-recovered tunnel.
	// So: skip the entire evaluation, in BOTH directions, and wait. The
	// SSID report, route-change events and the poll each re-post an eval
	// request, so the real decision runs the moment the network is
	// identified — a Default State of "connect" therefore still takes
	// effect at autostart, only a few seconds later.
	if ctx.SSID == "" && len(ctx.PhysicalIPs) == 0 {
		slog.Debug("automation: network unidentified — skipping evaluation",
			"reason", reason)
		return
	}

	// Context line: every evaluation states WHAT it judged against. This
	// is the first thing anyone diagnosing "the tunnel didn't come up"
	// needs, and it used to be missing entirely.
	ipStrs := make([]string, 0, len(ctx.PhysicalIPs))
	for _, ip := range ctx.PhysicalIPs {
		ipStrs = append(ipStrs, ip.String())
	}
	ifaces := make([]string, 0, len(ctx.Interfaces))
	for _, inf := range ctx.Interfaces {
		ifaces = append(ifaces, inf.Name)
	}
	slog.Info("automation: evaluating",
		"category", "network",
		"reason", reason,
		"tunnels", len(auto.PolicyTunnelNames()),
		"ssid", ctx.SSID,
		"gateway_mac", ctx.GatewayMAC,
		"gateway_ip", ctx.GatewayIP,
		"physical_ips", strings.Join(ipStrs, ","),
		"interfaces", strings.Join(ifaces, ","))

	// A tunnel the user has manually switched off (UI or tray menu) must
	// not be silently reconnected by its rules until they reconnect it by
	// hand once or the app restarts — the manual off wins over automation.
	manualOff := make(map[string]bool, len(settings.ManualOffTunnels))
	for _, n := range settings.ManualOffTunnels {
		manualOff[n] = true
	}
	// The mirror latch: a tunnel the user has manually switched ON must not
	// be silently torn down by its rules until they disconnect it by hand
	// once or the app restarts — the manual on wins over automation.
	manualOn := make(map[string]bool, len(settings.ManualOnTunnels))
	for _, n := range settings.ManualOnTunnels {
		manualOn[n] = true
	}

	active := make(map[string]bool)
	for _, n := range h.manager.ActiveTunnels() {
		active[n] = true
	}

	// acted records whether this round carried out a connect/disconnect.
	// blindTunnels collects tunnels skipped because their SSID rules are
	// undecidable (live Wi-Fi, no SSID) — the GUI is asked to re-read the
	// SSID so evaluation can resume. Both mean a decision is in flight or
	// deferred on data that may land without firing any event — re-sample
	// shortly (see settleRecheckDelay).
	var acted bool
	var blindTunnels []string

	for _, name := range auto.PolicyTunnelNames() {
		// A tunnel the user exempted from automation is never touched: its
		// rules stay stored and previewable, but the engine leaves it alone
		// — the durable counterpart to the per-session manual latches.
		if h.automationDisabled(name) {
			slog.Debug("automation: tunnel exempted (automation disabled)",
				"category", "network", "tunnel", name, "reason", reason)
			continue
		}
		// An unresolved address conflict parks the tunnel until the user
		// answers the dialog (stop automation / keep trying) — retrying into
		// the same "another adapter holds my address" wall is exactly the
		// loop the pause exists to break.
		if h.isAutoConnectPaused(name) {
			slog.Debug("automation: connect skipped (paused on address conflict, awaiting user decision)",
				"category", "network", "tunnel", name, "reason", reason)
			continue
		}
		// The situation a back-off reacted to is over as soon as the tunnel
		// is up, the user has taken over (either latch), or the network
		// changed — let the next attempt through.
		if active[name] || manualOff[name] || manualOn[name] || reason == "ssid-change" {
			h.clearAutoConnectBackoff(name)
		}
		// Single authoritative decision: the engine no longer re-implements
		// the gates (network-known, automation-disabled, address-conflict
		// pause, ssid-blind, policy/DNS block, back-off) — EvaluateTunnel
		// Decision applies them all, so preview and reconnect cannot drift.
		d := h.EvaluateTunnelDecision(name, settings, ctx)
		switch d.Action {
		case "connect":
			acted = true
			h.automationConnect(name, reason, ctx.SSID)
		case "disconnect":
			acted = true
			slog.Info("automation: rule disconnect",
				"category", "network",
				"tunnel", name, "reason", reason, "ssid", ctx.SSID)
			h.disconnectAutoManaged(name)
		case "unresolved":
			if d.SSIDBlind {
				blindTunnels = append(blindTunnels, name)
			}
			slog.Info("automation: skip",
				"category", "network",
				"tunnel", name, "reason", reason,
				"ssid", ctx.SSID, "why", d.Reason)
		case "blocked":
			slog.Info("automation: connect blocked by decision",
				"category", "network",
				"tunnel", name, "reason", reason,
				"ssid", ctx.SSID, "block_reason", d.BlockReason)
		case "deferred":
			slog.Debug("automation: connect deferred (back-off after repeated failures)",
				"category", "network", "tunnel", name, "reason", reason)
		case "skip-manual-off":
			slog.Info("automation: skip connect (manually switched off)",
				"category", "network",
				"tunnel", name, "reason", reason, "ssid", ctx.SSID)
		case "skip-manual-on":
			slog.Info("automation: skip disconnect (manually switched on)",
				"category", "network",
				"tunnel", name, "reason", reason, "ssid", ctx.SSID)
		default:
			// No action — log it anyway. Without this line an evaluation
			// that leaves everything alone is invisible in the log viewer,
			// and "why didn't my tunnel connect?" has no answer.
			slog.Info("automation: no action",
				"category", "network",
				"tunnel", name,
				"reason", reason,
				"decision", d.Action,
				"desired", d.Desired,
				"active", active[name],
				"ssid", ctx.SSID)
		}
	}

	// Ask the GUI to re-read the SSID on the blind EDGE (first blind tunnel
	// after a non-blind round). Re-sampling inside the helper cannot help:
	// on macOS only the GUI can read SSID, so the only way out of a blind
	// episode is a fresh GUI report. Edge-detecting keeps the 8s settle
	// recheck from re-notifying every round and spamming toasts.
	// 在 blind 边沿（由非 blind 轮进入首个 blind 隧道）请 GUI 重读 SSID。
	// helper 自己重采样无效：macOS 上只有 GUI 能读 SSID，唯一的出路是
	// GUI 重新上报。边沿检测避免 8s settle 重查每轮都通知、刷屏 toast。
	h.wifiMu.Lock()
	wasBlind := h.ssidBlindNotified
	nowBlind := len(blindTunnels) > 0
	h.ssidBlindNotified = nowBlind
	h.wifiMu.Unlock()
	if nowBlind && !wasBlind && h.server != nil {
		h.server.Broadcast(ipc.EventSSIDUnavailable,
			ipc.SSIDUnavailablePayload{Tunnels: blindTunnels})
		slog.Info("automation: asked GUI to re-read SSID",
			"category", "network", "tunnels", blindTunnels, "reason", reason)
	}

	// One-shot settle recheck: after an action or a blind skip, re-sample
	// the context shortly so the engine converges even when the healing
	// state change fires no event (the macOS case: no poll, and an SSID
	// returning to its old value transitions nothing). Deliberately not
	// scheduled from a settle recheck itself — see evalReasonSettle.
	if (acted || nowBlind) && reason != evalReasonSettle {
		go func() {
			select {
			case <-h.done:
				return
			case <-time.After(settleRecheckDelay):
			}
			h.requestAutomationEval(evalReasonSettle)
		}()
	}
}

// reconnectPolicyBlocked answers the monitor's question for one tunnel:
// may automation put it back up right now? It mirrors reevaluateAutomation
// exactly — fresh settings read, both policy maps count, the same manual
// latches, the same unidentified-network skip and the same SSID-blind
// gate — because the two paths acting on DIFFERENT verdicts is what lets a
// stale-handshake reconnect connect a tunnel whose rule says disconnect
// (reconfiguring the IP flaps en0, the flap reads as a dead connection, and
// the blind restore outran the rules). An ssid-blind decision is data-missing
// and waits for the GUI SSID re-read, exactly as in the engine. Any doubt it
// cannot resolve (settings unreadable) fails OPEN to the monitor's legacy
// behaviour: the engine evaluation is seconds away and remains the authority.
// 与实时引擎完全镜像（同样的门控、SSID-blind 门），避免重连路径在半已知
// 上下文里盖过规则、误连本应断开的隧道。
func (h *Helper) reconnectPolicyBlocked(name string) bool {
	if name == "" {
		return false
	}
	settings, err := h.loadUserSettings()
	if err != nil {
		slog.Debug("automation: reconnect gate cannot load settings", "tunnel", name, "error", err)
		// Fail open to legacy behaviour: the 30s engine evaluation is
		// seconds away and remains the authority.
		return h.automationDisabled(name) || h.isAutoConnectPaused(name)
	}
	settings.EnsureAutomation()
	ctx := h.currentNetworkContext()
	d := h.EvaluateTunnelDecision(name, settings, ctx)
	if !DecisionConnectAllowed(d) {
		slog.Info("automation: reconnect blocked by policy",
			"category", "network",
			"tunnel", name,
			"decision", d.Action,
			"network_known", d.NetworkKnown,
			"ssid_blind", d.SSIDBlind,
			"ssid", ctx.SSID,
			"exempted", d.Exempted,
			"paused", d.Paused)
		return true
	}
	return false
}

// automationDisabled reports whether the tunnel is exempted from automation
// by its sidecar flag. A read error or a missing store means "not disabled":
// automation keeps its normal authority, and the user's opt-out is the
// explicit exception rather than the default.
func (h *Helper) automationDisabled(name string) bool {
	if h.userTunnelStore == nil || name == "" {
		return false
	}
	meta, err := h.userTunnelStore.LoadMeta(name)
	if err != nil || meta == nil {
		return false
	}
	return meta.AutomationDisabled
}

// autoConnectBackoff tracks consecutive automation-connect failures for one
// tunnel so a tunnel that cannot come up (its address already held by
// another WireGuard client, a bad endpoint, ...) is not re-attempted on
// every poll tick. Each attempt tears down and recreates a Wintun adapter;
// the churn is what turned "TS453Dmini is connected" into a 30s bubble loop.
type autoConnectBackoff struct {
	failures  int
	nextRetry time.Time
}

// automationBackoffDelay is the pause after n consecutive failures:
// 30s, 1m, 2m, then 5m (capped). Kept as an explicit table so the schedule
// is obvious and testable.
func automationBackoffDelay(failures int) time.Duration {
	switch {
	case failures <= 1:
		return 30 * time.Second
	case failures == 2:
		return time.Minute
	case failures == 3:
		return 2 * time.Minute
	default:
		return 5 * time.Minute
	}
}

// autoConnectBackingOff reports whether the tunnel is inside its back-off
// window. Caller holds reevalMu (indirectly), the map is guarded by autoFailMu.
func (h *Helper) autoConnectBackingOff(name string) bool {
	h.autoFailMu.Lock()
	defer h.autoFailMu.Unlock()
	b, ok := h.autoConnectBackoff[name]
	if !ok {
		return false
	}
	return time.Now().Before(b.nextRetry)
}

// recordAutoConnectFailure increments the tunnel's failure streak and pushes
// its next retry out along automationBackoffDelay.
func (h *Helper) recordAutoConnectFailure(name string) {
	h.autoFailMu.Lock()
	defer h.autoFailMu.Unlock()
	b := h.autoConnectBackoff[name]
	b.failures++
	delay := automationBackoffDelay(b.failures)
	b.nextRetry = time.Now().Add(delay)
	h.autoConnectBackoff[name] = b
	slog.Info("automation: connect failure — backing off",
		"category", "network", "tunnel", name,
		"consecutive_failures", b.failures,
		"retry_in", delay.String())
}

// clearAutoConnectBackoff drops the tunnel's failure streak so the next poll
// may try again immediately. Called on success, on a manual action, and on a
// network change — any of which means the situation we backed off from is
// over.
func (h *Helper) clearAutoConnectBackoff(name string) {
	h.autoFailMu.Lock()
	defer h.autoFailMu.Unlock()
	if _, ok := h.autoConnectBackoff[name]; ok {
		delete(h.autoConnectBackoff, name)
		slog.Debug("automation: connect back-off cleared", "tunnel", name)
	}
}

// handleAutomationPreview is a read-only dry-run of the Automation
// engine: it reports the current network context and each rule-bearing
// tunnel's evaluated decision, without connecting or disconnecting
// anything. Backs `wireguideplus ctl automation` and answers "why did this
// tunnel (dis)connect?".
func (h *Helper) handleAutomationPreview(_ json.RawMessage) (interface{}, error) {
	settings, err := h.loadUserSettings()
	if err != nil {
		return nil, err
	}
	settings.EnsureAutomation()
	auto := settings.Automation

	ctx := h.currentNetworkContext()

	ipStrs := make([]string, 0, len(ctx.PhysicalIPs))
	for _, ip := range ctx.PhysicalIPs {
		ipStrs = append(ipStrs, ip.String())
	}

	active := make(map[string]bool)
	for _, n := range h.manager.ActiveTunnels() {
		active[n] = true
	}

	resp := ipc.AutomationPreviewResponse{
		SSID:        ctx.SSID,
		PhysicalIPs: ipStrs,
		GatewayMAC:  ctx.GatewayMAC,
		GatewayIP:   ctx.GatewayIP,
		Interfaces:  ctx.Interfaces,
	}
	if auto != nil {
		for _, name := range auto.PolicyTunnelNames() {
			// Preview draws from the SAME authoritative decision the engine
			// and reconnect monitor use, so it can no longer disagree with
			// what the engine would actually do — including the fail-closed
			// gates (unidentified network, ssid-blind) and the policy/DNS
			// block that the engine enforces before connecting.
			d := h.EvaluateTunnelDecision(name, settings, ctx)
			decision := "unmanaged"
			switch {
			case d.Exempted:
				decision = "disabled"
			case d.Action == "blocked":
				decision = "blocked"
			case d.Action == "unresolved" && d.SSIDBlind:
				// ssid-blind: the engine refuses to act on missing data,
				// so preview must not claim connect either.
				decision = "ssid-blind"
			case d.Action == "unresolved":
				// network-unidentified (no SSID and no physical IPs): the
				// engine takes no action this round.
				decision = "network-unidentified"
			case d.Action == "connect":
				if d.ManualOff {
					decision = "manual-off"
				} else {
					decision = "connect"
				}
			case d.Action == "disconnect":
				if d.ManualOn {
					decision = "manual-on"
				} else {
					decision = "disconnect"
				}
			case d.Action == "skip-manual-off":
				decision = "manual-off"
			case d.Action == "skip-manual-on":
				decision = "manual-on"
			case d.Action == "deferred":
				decision = "backoff"
			}
			resp.Tunnels = append(resp.Tunnels, ipc.AutomationTunnelDecision{
				Name:      name,
				RuleCount: len(auto.PerTunnel[name]),
				Decision:  decision,
				Active:    active[name],
				ManualOff: d.ManualOff,
				ManualOn:  d.ManualOn,
			})
		}
	}
	return resp, nil
}

// automationConnect brings up a tunnel a rule matched and records it in
// the auto-managed map. Caller holds reevalMu.
func (h *Helper) automationConnect(name, reason, ssid string) {
	if h.userTunnelStore == nil {
		slog.Warn("automation: tunnel store unavailable, cannot connect", "tunnel", name)
		return
	}
	cfg, err := h.userTunnelStore.Load(name)
	if err != nil {
		slog.Warn("automation: cannot load tunnel config", "tunnel", name, "error", err)
		return
	}

	// Policy validation sits BETWEEN the desired action and the tunnel
	// operation (principle 32): the automation engine decides WHAT it
	// wants; the policy layer decides whether that is allowed. Automation
	// is blocked by default on a true tie and never prompts — it logs and
	// notifies the tray instead (principle 25).
	if block := h.policyBlockFor(name); block != nil {
		slog.Warn("automation: connect blocked by policy",
			"category", "policy",
			"tunnel", name, "reason", block.Reason, "summary", block.Summary)
		h.server.Broadcast(ipc.EventPolicyBlocked, *block)
		return
	}

	// The DNS resolve path is exclusive among CONNECTED tunnels, which is a
	// runtime fact the configuration-only analyzer cannot see. A manual
	// connect gets parked and asks the user; automation has nobody to
	// answer, so it never waits — it skips and notifies, same as any other
	// policy block (principle 25).
	if h.tunnelClaimsDNSPath(name) {
		if blockers := h.dnsPathBlockers(name); len(blockers) > 0 {
			block := ipc.PolicyBlockedPayload{
				Tunnel: name,
				Reason: "dns",
				Summary: fmt.Sprintf("the system's DNS resolve path is already carried by %s — only one connected tunnel can carry it",
					strings.Join(blockers, ", ")),
			}
			slog.Warn("automation: connect blocked by DNS resolve path",
				"category", "policy", "tunnel", name, "blockers", blockers)
			h.server.Broadcast(ipc.EventPolicyBlocked, block)
			return
		}
	}

	slog.Info("automation: rule connect",
		"category", "network",
		"tunnel", name, "reason", reason, "ssid", ssid)
	h.connectMu.Lock()
	err = h.doConnectHeld(cfg)
	if err == nil {
		// Same firewall follow-up a manual connect does — otherwise a
		// headless automation connect never enforces the tunnel's DNS resolve path
		// DNS policy (issue #12).
		h.applyPostConnectFirewall(cfg)
	}
	h.connectMu.Unlock()
	if err != nil {
		slog.Warn("automation connect failed", "tunnel", name, "error", err)
		var acErr *network.AddressConflictError
		if errors.As(err, &acErr) {
			// The address is held by a different adapter: further attempts
			// die at the same step. Park the tunnel on a pause (and raise the
			// dialog) instead of feeding the backoff loop.
			h.pauseForAddressConflict(name, acErr.Address, acErr.Holder, "down")
			return
		}
		h.recordAutoConnectFailure(name)
		return
	}
	h.clearAutoConnectBackoff(name)
	h.wifiMu.Lock()
	h.autoConnectedBy[name] = ssid
	h.wifiMu.Unlock()
	// Notify GUI so it runs the same post-connect refresh as a manual connect.
	h.server.Broadcast(ipc.EventAutoConnect, ipc.AutoConnectPayload{TunnelName: name})
}

// disconnectAutoManaged tears down a tunnel that the wifi-rule
// engine auto-connected, then clears every cache that referenced it
// (activeCfgs, autoConnectedBy, in-flight retry). Without each of
// these cleanups the helper's various recovery paths would
// resurrect the tunnel: the reconnect monitor would fire its
// pending retry; manager.Disconnect()'s legacy "all tunnels" path
// would re-Connect from a stale activeCfgs entry; and the next
// SSID change handler would try to disconnect a tunnel already
// gone.
func (h *Helper) disconnectAutoManaged(name string) {
	if h.monitor != nil {
		h.monitor.CancelRetryFor(name)
	}
	if err := h.manager.DisconnectTunnel(name); err != nil {
		slog.Warn("automation disconnect failed", "tunnel", name, "error", err)
	}
	// If this tunnel carried the DNS resolve path policy, drop its enforcement.
	h.clearDNSPathIfOwner(name)
	h.mu.Lock()
	delete(h.activeCfgs, name)
	h.mu.Unlock()
	h.wifiMu.Lock()
	delete(h.autoConnectedBy, name)
	h.wifiMu.Unlock()
	// Prune the latency cache exactly as handleDisconnect does — otherwise
	// the status broadcast keeps reporting the dead tunnel's last RTT.
	h.latencyMu.Lock()
	delete(h.latencyByTunnel, name)
	delete(h.latencyProbeByTunnel, name)
	h.latencyMu.Unlock()
	h.maybeArmShutdownAfterTeardown("rule-driven disconnect, no GUI attached")
}
