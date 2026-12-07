package ipc

import (
	"github.com/imonior/wireguide-plus/internal/domain"
	"github.com/imonior/wireguide-plus/internal/wifi"
)

// Empty is used for requests/responses with no payload.
type Empty struct{}

// PingResponse is returned from Helper.Ping.
type PingResponse struct {
	Version    string `json:"version"`     // IPC protocol version
	AppVersion string `json:"app_version"` // Application version (e.g. "0.1.5")
	PID        int    `json:"pid"`
}

// ConnectRequest is the parameter for Tunnel.Connect.
type ConnectRequest struct {
	Config *domain.WireGuardConfig `json:"config"`
}

// ConnectionStatus is the wire representation of the tunnel connection state.
// It is a direct alias of the domain type — there used to be a separate
// `ConnectionStatusDTO` here that drifted from the tunnel package's Status
// struct and caused a `handshake_age` vs `last_handshake` field-name bug in
// the frontend. Unifying on the domain type prevents that class of bug.
type ConnectionStatus = domain.ConnectionStatus

// ReconnectStateDTO describes ongoing reconnection.
type ReconnectStateDTO struct {
	Reconnecting bool   `json:"reconnecting"`
	Attempt      int    `json:"attempt"`
	MaxAttempts  int    `json:"max_attempts"`
	NextRetry    string `json:"next_retry,omitempty"`
}

// LogEntry is a single structured log record forwarded from the helper
// to the GUI (and from the GUI to the frontend LogViewer). We keep it flat
// — no nested attrs — because the viewer just renders a one-line per entry.
type LogEntry struct {
	Time     string `json:"time"`     // RFC3339
	Level    string `json:"level"`    // "debug" | "info" | "warn" | "error"
	Source   string `json:"source"`   // "helper" | "gui"
	Category string `json:"category"` // one of logging.ValidCategories ("app" when unset)
	Message  string `json:"message"`  // human-readable text (already includes attrs)
}

// SetPinInterfaceRequest is the parameter for Network.SetPinInterface.
type SetPinInterfaceRequest struct {
	Enabled bool `json:"enabled"`
}

// SetHealthCheckRequest is the parameter for Monitor.SetHealthCheck.
type SetHealthCheckRequest struct {
	Enabled bool `json:"enabled"`
}

// SetPreventSystemSleepRequest is the parameter for
// Monitor.SetPreventSystemSleep.
type SetPreventSystemSleepRequest struct {
	Enabled bool `json:"enabled"`
}

// SetLogLevelRequest is the parameter for Helper.SetLogLevel.
type SetLogLevelRequest struct {
	Level string `json:"level"` // "debug" | "info" | "warn" | "error"
}

// DisconnectRequest is the parameter for Tunnel.Disconnect.
// If TunnelName is empty, all tunnels are disconnected (backward compat).
type DisconnectRequest struct {
	TunnelName string `json:"tunnel_name,omitempty"`
}

// RenameRequest is the parameter for Tunnel.Rename. Helper-side rename
// closes the connect/disconnect serialization window so a Connect arriving
// between the GUI's "is it active?" check and the file rename can't leave
// the new name in activeCfgs while the file path moved underneath it.
type RenameRequest struct {
	OldName string `json:"old_name"`
	NewName string `json:"new_name"`
}

// DNSPathConflictPayload is broadcast (EventDNSPathConflict) when a manual
// connect is parked behind another tunnel that already owns the system's
// DNS resolve path. Blockers lists the connected tunnels holding it.
type DNSPathConflictPayload struct {
	Tunnel   string   `json:"tunnel"`
	Blockers []string `json:"blockers"`
}

// DNSPathResolveRequest is the answer to a parked connect
// (Tunnel.ResolveDNSPathConflict). Action is "disable" (waive this tunnel's
// DNS resolve path claim and let the connect through — the GUI has already
// persisted the switch change) or "cancel" (abort the connect).
type DNSPathResolveRequest struct {
	Tunnel string `json:"tunnel"`
	Action string `json:"action"`
}

// DNSPathResolveAction values for DNSPathResolveRequest.Action.
const (
	DNSPathResolveDisable = "disable"
	DNSPathResolveCancel  = "cancel"
)

// ResumeAutoConnectRequest lifts the address-conflict auto-connect pause on
// one tunnel (Tunnel.ResumeAutoConnect) — the conflict dialog's "keep
// trying" answer.
type ResumeAutoConnectRequest struct {
	Tunnel string `json:"tunnel"`
}

// AddressConflictsResponse is the pull counterpart of EventAddressConflict
// (Tunnel.PendingAddressConflicts): the conflicts whose tunnels remain
// paused on an unresolved conflict, awaiting the user's decision.
type AddressConflictsResponse struct {
	Conflicts []AddressConflictPayload `json:"conflicts"`
}

// ActiveTunnelsResponse lists all currently active tunnel names.
type ActiveTunnelsResponse struct {
	Names []string `json:"names"`
}

// BoolResponse wraps a single bool.
type BoolResponse struct {
	Value bool `json:"value"`
}

// StringResponse wraps a single string.
type StringResponse struct {
	Value string `json:"value"`
}

// RequestQuitResponse is returned from Helper.RequestQuit. NotifiedGUI
// distinguishes "the app is shutting down" from "there was no app, just a
// stray helper, and it's now stopping" so `ctl stop` can say which.
type RequestQuitResponse struct {
	NotifiedGUI bool `json:"notified_gui"`
}

// WifiSSIDPayload is broadcast by the helper whenever the system's
// active Wi-Fi SSID changes. The automation engine re-evaluates each
// tunnel's Automation policy against the new context and triggers
// Connect / Disconnect accordingly.
type WifiSSIDPayload struct {
	OldSSID string `json:"old_ssid"`
	NewSSID string `json:"new_ssid"`
}

// ReportSSIDRequest is sent by the GUI to push the current SSID into the
// helper. On macOS 14+ the helper (a root LaunchDaemon) cannot read SSID
// via CoreWLAN because Location Services permission is tied to the GUI
// bundle. The GUI polls and forwards changes via this method.
type ReportSSIDRequest struct {
	SSID string `json:"ssid"`
}

// AutoConnectPayload is broadcast by the helper after a Wi-Fi rule auto-connects
// a tunnel. The GUI handles this by running the same post-connect refresh
// (refreshTunnels + refreshStatus) as after a manual connect click.
type AutoConnectPayload struct {
	TunnelName string `json:"tunnel_name"`
}

// SSIDUnavailablePayload is broadcast (EventSSIDUnavailable) when automation
// skipped one or more tunnels whose rules depend on an SSID that could not be
// read despite a live Wi-Fi uplink. Tunnels names the held tunnels so the GUI
// can tell the user which automation is paused. The actionable content is the
// event itself: the GUI re-probes the SSID and reports it back, which lets the
// next evaluation resume without waiting for a Wi-Fi transition.
// SSIDUnavailablePayload 在自动化因“有 WiFi 链路但读不到 SSID”跳过隧道时
// 广播。Tunnels 列出被暂停的隧道，便于 GUI 告知用户。事件本身即行动信号：
// GUI 重新探测并上报 SSID，下一次评估即可恢复，无需等 WiFi 状态变化。
type SSIDUnavailablePayload struct {
	Tunnels []string `json:"tunnels"`
}

// AddressConflictPayload is broadcast (EventAddressConflict) when another
// client already owns one of our tunnel addresses on a different adapter,
// and is what Tunnel.PendingAddressConflicts returns per unresolved conflict.
// Software is the inferred owner ("WireGuard (official client)" for a
// WireGuardTunnel$* service adapter, "unknown" otherwise); Adapter is the
// conflicting interface name; State is the tunnel's connection state at the
// moment of detection ("active", "down" or "unknown") so the dialog can
// describe what is happening right now. Until the user answers the dialog
// the tunnel's auto-connect stays paused — but the helper never forcibly
// disconnects or permanently opts the tunnel out: the user's click drives
// any change.
type AddressConflictPayload struct {
	Tunnel   string `json:"tunnel"`
	Address  string `json:"address"`
	Adapter  string `json:"adapter"`
	Software string `json:"software"`
	State    string `json:"state"`
}

// CriticalErrorPayload describes a permanently-dead helper goroutine.
// Where is the goSafe name (e.g. "eventLoop", "latencyLoop"); Detail is a
// short human-readable summary of the last panic / restart-budget breach.
type CriticalErrorPayload struct {
	Where  string `json:"where"`
	Detail string `json:"detail"`
}

// SettingsChangedPayload carries a single applied setting so a running
// GUI can reflect a change made through another client (the CLI). Only
// the field for the changed setting is non-nil.
type SettingsChangedPayload struct {
	HealthCheck        *bool   `json:"health_check,omitempty"`
	PreventSystemSleep *bool   `json:"prevent_system_sleep,omitempty"`
	PinInterface       *bool   `json:"pin_interface,omitempty"`
	LogLevel           *string `json:"log_level,omitempty"`
	// ProxyMode / ProxyURL mirror the persisted proxy (used for update
	// checks) so a change applied through another client — the CLI — is
	// reflected live in the Settings UI, the same role the fields above
	// play for the live-apply toggles. They were never part of this
	// payload before, which left the GUI's proxy reflection code dead.
	ProxyMode *string `json:"proxy_mode,omitempty"`
	ProxyURL  *string `json:"proxy_url,omitempty"`
}

// AutomationPreviewResponse is the read-only result of Automation.Preview:
// the network context the helper currently sees plus each rule-bearing
// tunnel's evaluated decision. No connect/disconnect is performed.
type AutomationPreviewResponse struct {
	SSID        string                     `json:"ssid"`
	PhysicalIPs []string                   `json:"physical_ips"`
	GatewayMAC  string                     `json:"gateway_mac"`
	GatewayIP   string                     `json:"gateway_ip"`
	Interfaces  []wifi.InterfaceInfo       `json:"interfaces"`
	Tunnels     []AutomationTunnelDecision `json:"tunnels"`
}

// AutomationTunnelDecision is one tunnel's evaluated desired state.
type AutomationTunnelDecision struct {
	Name      string `json:"name"`
	RuleCount int    `json:"rule_count"`
	Decision  string `json:"decision"` // "connect" | "disconnect" | "unmanaged" | "manual-off" | "manual-on"
	Active    bool   `json:"active"`
	// ManualOff reports that the user manually switched the tunnel off;
	// while latched, a matching "connect" rule is suppressed.
	ManualOff bool `json:"manual_off"`
	// ManualOn reports that the user manually switched the tunnel on;
	// while latched, a matching "disconnect" rule is suppressed.
	ManualOn bool `json:"manual_on"`
}
