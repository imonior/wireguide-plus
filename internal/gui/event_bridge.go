package gui

import (
	"encoding/json"
	"log/slog"
	"sort"
	"sync"

	"github.com/imonior/wireguide-plus/internal/domain"
	"github.com/imonior/wireguide-plus/internal/ipc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// outOfRangeTargets collects the probe targets that are no longer routed
// through the tunnel meant to carry them.
//
// The condition can appear *after* a target was accepted: AllowedIPs can be
// edited, and a hostname can resolve to a different address on a later
// lookup. The setting is deliberately kept (deleting a user's input because
// its target moved would be worse than a warning), so the only thing left to
// do is say so — which is what this list feeds: the status bubble's amber
// warning line and the editor's marking on the affected row.
//
// The primary tunnel's results ride in status.LatencyProbeResults; the other
// tunnels' arrive in status.Tunnels, which is only populated when more than
// one tunnel is active. Both are consulted, and duplicates collapse — the
// same address can legitimately appear as two slots.
func outOfRangeTargets(status ipc.ConnectionStatus) []string {
	seen := make(map[string]bool)
	var out []string
	add := func(r domain.ProbeResult) {
		if r.Coverage != "outside" || r.Target == "" || seen[r.Target] {
			return
		}
		seen[r.Target] = true
		out = append(out, r.Target)
	}
	for _, r := range status.LatencyProbeResults {
		add(r)
	}
	for _, ts := range status.Tunnels {
		for _, r := range ts.LatencyProbeResults {
			add(r)
		}
	}
	sort.Strings(out)
	return out
}

// eventBridge forwards IPC notifications from the helper to Wails events the
// frontend subscribes to. It also exposes `Resubscribe()` so the helper
// lifecycle monitor can re-establish the event stream after a helper restart.
type eventBridge struct {
	app     *application.App
	clients *ipc.ClientHolder
	// onStatusChange is the cheap hook called for every status event — it
	// updates the tray icon's label/tooltip without any IPC or disk work so
	// the event loop goroutine never blocks on it.
	//
	// It receives BOTH tunnel sets: activeNames (connecting/connected/
	// disconnecting — lifecycle truth) and establishedNames (setup really
	// finished — what the icon and the tray bubble may claim). The two are
	// different on purpose; see Manager.EstablishedTunnels.
	//
	// outOfRange lists probe targets that an established tunnel no longer
	// routes (AllowedIPs edited, a DDNS name moved). It travels with the
	// status because nothing else notices: the target was valid when saved,
	// so only a fresh evaluation can catch it.
	onStatusChange func(activeNames []string, establishedNames []string, handshakeMap map[string]bool, outOfRange []string)
	// onReconcileHistory is called on every status event with the active
	// tunnel set + per-tunnel rx/tx so the history store can record sessions
	// that were started or ended by the helper itself (auto-reconnect on
	// wake, wifi rules, health-check recovery). nil when the bridge runs
	// without a history store.
	onReconcileHistory func(activeNames []string, handshakeMap map[string]bool, rx, tx map[string]int64, reason string)
	// onQuitRequested terminates the app. Fired for ipc.EventQuit, which
	// the helper broadcasts when someone runs `wireguideplus ctl stop`.
	onQuitRequested func()

	mu           sync.Mutex
	subscribedTo *ipc.Client // tracks which client we're currently subscribed on
}

func newEventBridge(
	app *application.App,
	clients *ipc.ClientHolder,
	onStatusChange func(activeNames []string, establishedNames []string, handshakeMap map[string]bool, outOfRange []string),
	onReconcileHistory func(activeNames []string, handshakeMap map[string]bool, rx, tx map[string]int64, reason string),
	onQuitRequested func(),
) *eventBridge {
	return &eventBridge{
		app:                app,
		clients:            clients,
		onStatusChange:     onStatusChange,
		onReconcileHistory: onReconcileHistory,
		onQuitRequested:    onQuitRequested,
	}
}

// start attaches the event subscription to the current client.
func (b *eventBridge) start() {
	b.resubscribe()
}

// Resubscribe re-attaches after a helper restart. Called by the health monitor
// right after it swaps the client in the holder.
//
// Race safety: the old goroutine (from the previous Subscribe call) will
// terminate on its own when the old connection's read loop returns an error
// (the dead socket gets closed). The new Subscribe call starts a fresh
// goroutine on the new client. There is no shared mutable state between the
// two goroutines — the subscribedTo guard prevents double-subscribing on the
// same client, and the old goroutine's callback becomes a no-op once its
// connection is gone.
func (b *eventBridge) Resubscribe() {
	b.resubscribe()
	// Let the frontend know that state is now fresh — it should re-fetch the
	// tunnel list and status since the helper lost any in-memory state.
	b.app.Event.Emit("helper_reset", struct{}{})
}

func (b *eventBridge) resubscribe() {
	c := b.clients.Get()
	if c == nil {
		return
	}

	b.mu.Lock()
	if b.subscribedTo == c {
		b.mu.Unlock()
		return // already subscribed on this exact client
	}
	b.subscribedTo = c
	b.mu.Unlock()

	if err := c.Subscribe(b.handleEvent); err != nil {
		slog.Warn("event subscription failed", "error", err)
		// Reset subscribedTo so a subsequent Resubscribe can retry.
		b.mu.Lock()
		b.subscribedTo = nil
		b.mu.Unlock()
	}
}

func (b *eventBridge) handleEvent(method string, params json.RawMessage) {
	switch method {
	case ipc.EventStatus:
		var status domain.ConnectionStatus
		if err := json.Unmarshal(params, &status); err != nil {
			slog.Debug("event bridge: unmarshal status failed", "error", err)
		} else {
			b.app.Event.Emit("status", status)
			// Build the handshake map once — the history reconciler needs it
			// just as much as the tray icon: a tunnel must not open a history
			// session before it has actually handshook.
			hsMap := make(map[string]bool)
			for _, ts := range status.Tunnels {
				hsMap[ts.TunnelName] = ts.LastHandshake != ""
			}
			if status.TunnelName != "" {
				hsMap[status.TunnelName] = status.LastHandshake != ""
			}
			if b.onStatusChange != nil {
				b.onStatusChange(status.ActiveTunnels, status.EstablishedTunnels, hsMap, outOfRangeTargets(status))
			}
			if b.onReconcileHistory != nil {
				rx := make(map[string]int64, len(status.Tunnels)+1)
				tx := make(map[string]int64, len(status.Tunnels)+1)
				for _, ts := range status.Tunnels {
					rx[ts.TunnelName] = ts.RxBytes
					tx[ts.TunnelName] = ts.TxBytes
				}
				if status.TunnelName != "" {
					rx[status.TunnelName] = status.RxBytes
					tx[status.TunnelName] = status.TxBytes
				}
				b.onReconcileHistory(status.ActiveTunnels, hsMap, rx, tx, "")
			}
		}
	case ipc.EventReconnect:
		var dto ipc.ReconnectStateDTO
		if err := json.Unmarshal(params, &dto); err != nil {
			slog.Debug("event bridge: unmarshal reconnect failed", "error", err)
		} else {
			b.app.Event.Emit("reconnect", ReconnectEvent{
				Reconnecting: dto.Reconnecting,
				Attempt:      dto.Attempt,
				MaxAttempts:  dto.MaxAttempts,
			})
		}
	case ipc.EventLog:
		// Helper-side slog record: forward as-is to the frontend. The
		// LogViewer subscribes to the "log" Wails event and appends each
		// entry. Without this bridge the helper's stderr output is swallowed
		// by osascript during spawn and the viewer stays empty forever.
		var entry ipc.LogEntry
		if err := json.Unmarshal(params, &entry); err != nil {
			slog.Debug("event bridge: unmarshal log entry failed", "error", err)
		} else {
			b.app.Event.Emit("log", entry)
		}
	case ipc.EventWifiSSID:
		// SSID change from the helper's wifi monitor. The frontend
		// re-evaluates the automation policy and decides whether to
		// (dis)connect a tunnel.
		var payload ipc.WifiSSIDPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal wifi_ssid failed", "error", err)
		} else {
			b.app.Event.Emit("wifi_ssid", payload)
		}
	case ipc.EventAutoConnect:
		// Helper auto-connected a tunnel via Wi-Fi rules. Frontend must run
		// the same post-connect refresh (refreshTunnels + refreshStatus) as
		// after a manual connect click so the UI and tray update correctly.
		var payload ipc.AutoConnectPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal auto_connect failed", "error", err)
		} else {
			b.app.Event.Emit("auto_connected", payload)
		}
	case ipc.EventSSIDUnavailable:
		// Automation held one or more tunnels because an SSID-conditioned
		// rule could not be judged: a Wi-Fi uplink is up but no SSID value
		// arrived (data missing, not "SSID mismatch"). Tell the user which
		// tunnels are paused, then re-probe CoreWLAN here — on macOS only
		// the GUI can read SSID, so a fresh report is the only way to
		// release the helper's fail-closed hold. The re-probe is coalesced
		// and backs off, so repeated notices cannot spin and a permission
		// grant arriving after the first attempts still releases the hold.
		// 自动化因“有 WiFi 链路但读不到 SSID”暂停了若干隧道（数据缺失，
		// 非“SSID 不匹配”）。告知用户哪些隧道被暂停，并在此重探测 CoreWLAN：
		// macOS 上只有 GUI 能读 SSID，新上报是解除 helper fail-closed 的
		// 唯一途径。重探测已合并且带退避，重复通知不会空转，晚授予权限也能生效。
		var payload ipc.SSIDUnavailablePayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal ssid_unavailable failed", "error", err)
		} else {
			slog.Info("automation held tunnels: SSID unreadable",
				"category", "network", "tunnels", payload.Tunnels)
			b.app.Event.Emit("ssid_unavailable", payload)
			RequestSSIDReprobe()
		}
	case ipc.EventPolicyBlocked:
		// Automation refused to connect a tunnel because its policies
		// conflict with another tunnel (principle 25). The helper already
		// logged it; the frontend raises a passive notification — never a
		// modal, because automation runs unattended and must not wait.
		var payload ipc.PolicyBlockedPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal policy_blocked failed", "error", err)
		} else {
			slog.Warn("automation connect blocked by policy",
				"category", "policy", "tunnel", payload.Tunnel, "reason", payload.Reason)
			b.app.Event.Emit("policy_blocked", payload)
		}
	case ipc.EventAddressConflict:
		// Another adapter holds a tunnel's address; the helper has paused
		// that tunnel's automation and the frontend must keep an interactive
		// dialog up until the user answers it (stop automation / keep
		// trying). The window is raised if hidden — "resident until
		// handled" is meaningless if nobody can see the dialog.
		var payload ipc.AddressConflictPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal address_conflict failed", "error", err)
		} else {
			go showDock()
			b.app.Event.Emit("address_conflict", payload)
		}
	case ipc.EventDNSPathConflict:
		// A manual connect parked on the machine-wide DNS resolve-path
		// claim; the frontend offers the two answers (waive / cancel).
		var payload ipc.DNSPathConflictPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal dns_path_conflict failed", "error", err)
		} else {
			b.app.Event.Emit("dns_path_conflict", payload)
		}
	case ipc.EventEgressInterfaceLost:
		// A tunnel pinned to a physical NIC lost it; the frontend offers
		// wait / auto / pick-another. Not auto-resolved server-side because
		// leaking traffic out an unchosen interface is what the pin
		// prevents.
		var payload ipc.EgressInterfaceLostPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal egress_interface_lost failed", "error", err)
		} else {
			b.app.Event.Emit("egress_interface_lost", payload)
		}
	case ipc.EventQuit:
		// `wireguideplus ctl stop` — the user asked for the whole app to go
		// away. Run the same teardown the tray's Quit item does.
		//
		// In a goroutine: we're on the event-stream read loop, and
		// quitApp's doShutdown makes blocking RPCs back to the helper.
		// Quitting inline would deadlock — the helper can't answer while
		// this goroutine is the one that has to read its reply.
		slog.Info("event bridge: quit requested by CLI")
		if b.onQuitRequested != nil {
			go b.onQuitRequested()
		}
	case ipc.EventSettingsChanged:
		// A setting was applied through another client (the CLI). Forward
		// the changed value so the Settings UI updates its toggle live.
		var payload ipc.SettingsChangedPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Debug("event bridge: unmarshal settings_changed failed", "error", err)
		} else {
			b.app.Event.Emit("settings_changed", payload)
		}
	case ipc.EventCriticalError:
		// A helper background goroutine has died permanently. Surface to
		// the frontend so the user knows tunnel state may stop updating
		// (eventLoop) or wifi rules may stop firing (ssidStartupRule, etc.).
		var payload ipc.CriticalErrorPayload
		if err := json.Unmarshal(params, &payload); err != nil {
			slog.Warn("event bridge: unmarshal critical_error failed", "error", err)
		} else {
			slog.Error("helper background goroutine died permanently", "where", payload.Where, "detail", payload.Detail)
			b.app.Event.Emit("critical_error", payload)
		}
	}
}
