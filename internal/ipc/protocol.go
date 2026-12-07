// Package ipc provides JSON-RPC 2.0 IPC between GUI and helper processes.
package ipc

import (
	"encoding/json"
	"fmt"
)

// Protocol version uses simple major.minor semver:
//   - MAJOR bumps when fields are RENAMED or REMOVED, or a method's
//     semantics change incompatibly. Helper and GUI with different
//     MAJOR versions refuse to talk.
//   - MINOR bumps when fields are ADDED to existing requests/responses
//     or NEW methods are introduced. Older clients ignore the extra
//     fields; newer clients tolerate older servers via optional
//     handling.
//
// The on-the-wire format is "major.minor" so this stays trivial to
// compare in protocol_test.go.
// Minor 1 added Request.Transient and Helper.RequestQuit / event.quit.
// All three are additive: an older helper ignores the Transient field
// (treating a CLI client as a control connection, i.e. the pre-1.1
// behaviour) and answers RequestQuit with method-not-found, which the
// CLI reports as "this helper is too old to stop from the CLI".
const (
	ProtocolMajor = 1
	ProtocolMinor = 1
)

// ProtocolVersion is the canonical "major.minor" string used in
// PingResponse.Version. Mismatched majors abort the handshake.
// Derived from the constants above so bumping them cannot silently
// leave the wire string behind.
var ProtocolVersion = fmt.Sprintf("%d.%d", ProtocolMajor, ProtocolMinor)

// MajorVersionMatches reports whether two "major.minor" version strings
// share the same MAJOR. A missing dot is treated as MAJOR-only
// (backward-compatible with the legacy "1" wire format from old helpers).
func MajorVersionMatches(a, b string) bool {
	return majorOf(a) == majorOf(b)
}

func majorOf(v string) string {
	for i := 0; i < len(v); i++ {
		if v[i] == '.' {
			return v[:i]
		}
	}
	return v
}

// Request is a JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      uint64          `json:"id,omitempty"` // 0 for notifications
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`

	// Transient marks a short-lived client (the `wireguideplus ctl` CLI) that
	// must NOT be counted as a control connection. Control connections
	// drive the helper's shutdown grace window: attaching cancels it and
	// detaching re-arms it. A CLI command connects and exits within
	// milliseconds, so without this flag every `ctl` invocation would
	// re-arm the 10s "GUI disconnected" window and cut a GUI-less
	// helper's remaining life down to 10 seconds — the CLI would be
	// killing the very helper it just talked to.
	//
	// The GUI leaves this false: it is the connection whose presence
	// legitimately means "the user wants WireGuide running".
	Transient bool `json:"transient,omitempty"`
}

// Response is a JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      uint64          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is a JSON-RPC 2.0 error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

// Error codes
const (
	ErrCodeParseError     = -32700
	ErrCodeInvalidRequest = -32600
	ErrCodeMethodNotFound = -32601
	ErrCodeInvalidParams  = -32602
	ErrCodeInternalError  = -32603
	ErrCodeAppError       = -32000
)

// RPC method names
const (
	MethodPing     = "Helper.Ping"
	MethodShutdown = "Helper.Shutdown"
	// MethodForceShutdown is the escalation when MethodShutdown is ignored
	// or replied to with an error. The helper handler immediately
	// terminates the process (os.Exit) without running the graceful
	// teardown — used by the GUI's upgrade path when a wedged helper
	// must be cleared. The GUI cannot kill the helper from outside
	// because the helper runs as root/SYSTEM and the GUI is a normal
	// user, so cross-privilege kill is the helper's job.
	MethodForceShutdown = "Helper.ForceShutdown"
	MethodSubscribe     = "Helper.Subscribe"
	MethodSetLogLevel   = "Helper.SetLogLevel"
	MethodConnect       = "Tunnel.Connect"
	MethodDisconnect    = "Tunnel.Disconnect"
	MethodStatus        = "Tunnel.Status"
	MethodIsConnected   = "Tunnel.IsConnected"
	MethodActiveName    = "Tunnel.ActiveName"
	MethodActiveTunnels = "Tunnel.ActiveTunnels"
	// MethodEstablishedTunnels is the "is it really up?" counterpart of
	// MethodActiveTunnels. Active also includes StateConnecting and
	// stateDisconnecting, so anything that renders a connected badge must
	// ask this one instead: a tunnel still trying to resolve its endpoint
	// must not read as up.
	MethodEstablishedTunnels = "Tunnel.EstablishedTunnels"
	// MethodProbeNow asks the helper to run one latency probe cycle
	// immediately instead of waiting for the next 30s tick. The GUI calls
	// it after the probe targets change: without it a target the user just
	// typed either showed no row at all, or kept the previous address's
	// reading, for up to half a minute — which reads as "the field does
	// nothing". It takes no parameters and probes every connected tunnel
	// (bounded by latencyPoolSize), the same work one periodic tick does.
	MethodProbeNow = "Tunnel.ProbeNow"
	// MethodRename runs inside the helper because it has to take connectMu
	// to make "is the tunnel active?" + file rename atomic with respect to
	// Connect / Disconnect / wifi-rule auto-connect. Splitting it into
	// GUI-side file ops + helper-side lock/unlock IPC creates a TOCTOU
	// window the helper-only design avoids. The architectural cost
	// (helper imports storage) is accepted; the helper's storage usage is
	// confined to this single method + read-only Load for wifi rules.
	MethodRename = "Tunnel.Rename"
	// MethodResolveDNSPathConflict is how the GUI answers a held connect.
	// The helper parks a manual connect when the tunnel asks for the DNS
	// resolve path while another connected tunnel already owns it, and
	// waits for this call: action "disable" waives this tunnel's claim and
	// lets the connect through, action "cancel" aborts it.
	MethodResolveDNSPathConflict = "Tunnel.ResolveDNSPathConflict"
	// MethodResumeAutoConnect is the conflict dialog's "keep trying" answer:
	// it lifts the address-conflict auto-connect pause for one tunnel. The
	// next evaluation retries; if the other adapter still holds the address
	// the tunnel pauses again and the dialog is re-raised.
	MethodResumeAutoConnect = "Tunnel.ResumeAutoConnect"
	// MethodPendingAddressConflicts returns the conflicts still awaiting a
	// user decision. The GUI pulls it on startup: a pause can predate the GUI
	// (the helper outlives it), and "the dialog stays up until handled" is
	// only true if a freshly-loaded GUI can discover the pending ones.
	MethodPendingAddressConflicts = "Tunnel.PendingAddressConflicts"
	// MethodClearDNSPathEnforcement tears down any LIVE DNS resolve path
	// enforcement immediately. The GUI calls it when the master switch
	// turns OFF: with the feature off the per-tunnel enforcement a still-
	// connected tunnel installed must not outlive the toggle (the
	// per-tunnel switches are hidden and gated, but firewall rules are
	// runtime state, not config). A no-op when nothing is enforcing.
	MethodClearDNSPathEnforcement = "Tunnel.ClearDNSPathEnforcement"
	MethodSetHealthCheck          = "Monitor.SetHealthCheck"
	MethodSetPreventSystemSleep   = "Monitor.SetPreventSystemSleep"
	MethodSetPinInterface         = "Network.SetPinInterface"
	MethodReportSSID              = "Wifi.ReportSSID"
	// MethodAutomationPreview is a read-only dry-run: it evaluates the
	// current Automation rules against the current network context and
	// returns each tunnel's decision WITHOUT connecting/disconnecting.
	MethodAutomationPreview = "Automation.Preview"
	// MethodAutomationReevaluate asks the helper to run one automation
	// evaluation right now. The GUI calls it after saving a tunnel's
	// Automation policy: without it a rule or Default State edit only
	// took effect on the next network event (SSID change / route change /
	// poll), so "default: connect" looked broken until the Wi-Fi flapped.
	MethodAutomationReevaluate = "Automation.Reevaluate"
	// MethodRequestQuit asks the helper to bring the WHOLE app down —
	// this is `wireguideplus ctl stop`. It is deliberately NOT the same as
	// MethodShutdown: shutting the helper down while the GUI is still
	// running just makes the GUI's health monitor respawn it (and prompt
	// for an admin password on macOS). Instead the helper broadcasts
	// EventQuit so a connected GUI terminates itself, and the GUI's own
	// shutdown path then stops the helper. With no GUI attached the
	// helper simply shuts itself down.
	MethodRequestQuit = "Helper.RequestQuit"
	// MethodRepairLogOwnership asks the privileged helper to chown its
	// user-side log directory (and every log file in it) back to the
	// desktop user. The GUI runs unprivileged and cannot chown a directory
	// the root helper created, so when the GUI discovers at startup that its
	// log directory is not writable it asks the helper (running as root) to
	// repair ownership and retries, instead of aborting.
	MethodRepairLogOwnership = "Helper.RepairLogOwnership"
	// MethodRepairTunnelOwnership asks the privileged helper to chown the
	// user's tunnels directory (and every .conf / .meta.json in it) back to
	// the desktop user. The root helper rewrites tunnel files during
	// endpoint failover; before saves handed ownership back to the
	// directory's owner, those files ended up root-owned at 0600 and the
	// unprivileged GUI could no longer read them — the tunnel vanished from
	// its list while the helper still counted it as active. The GUI calls
	// this when loading a tunnel fails with a permission error so the files
	// already on disk get repaired without waiting for the next helper
	// restart (which repairs them at startup too).
	// MethodRepairTunnelOwnership 请求特权 helper 把用户的隧道目录（及其中的
	// 每个 .conf / .meta.json）chown 回桌面用户。root helper 在端点自动切换时
	// 会重写隧道文件；在保存尚未归还目录属主的版本上，这些文件会变成 root
	// 属主的 0600，未提权的 GUI 无法再读——隧道从列表消失而 helper 侧仍计为
	// 活跃。GUI 在加载隧道遇到权限错误时调用此方法，让磁盘上已损坏的文件
	// 立即修复，而不必等待下一次 helper 重启（重启时同样会修复）。
	MethodRepairTunnelOwnership = "Helper.RepairTunnelOwnership"
)

// Event names (server → client notifications)
const (
	EventStatus      = "event.status"
	EventReconnect   = "event.reconnect"
	EventLog         = "event.log"
	EventWifiSSID    = "event.wifi_ssid"
	EventAutoConnect = "event.auto_connect"
	// EventQuit tells a connected GUI to terminate — the platform-agnostic
	// half of `wireguideplus ctl stop`. The GUI runs its normal quit path
	// (which disconnects tunnels and stops the helper), so no per-OS
	// "quit that application" mechanism is needed.
	EventQuit = "event.quit"
	// EventCriticalError signals that a background goroutine inside the
	// helper has died permanently (e.g. exceeded goSafe restart budget).
	// The GUI is expected to surface this via a banner/toast so the user
	// knows tunnels may no longer reflect real state.
	EventCriticalError = "event.critical_error"
	// EventSettingsChanged is broadcast when a monitor/network setting is
	// applied via IPC (health check, pin interface, log level) — usually
	// from the CLI. It carries the changed value so a running GUI can
	// update its toggle without racing a re-read of config.json.
	EventSettingsChanged = "event.settings_changed"
	// EventEgressInterfaceLost is broadcast when a tunnel that has a
	// manually pinned physical egress interface loses that interface
	// (NIC unplugged, Wi-Fi dropped, driver disabled). The tunnel stays
	// pinned and therefore disconnected — it does NOT silently fail over
	// to another NIC, because leaking traffic out an unchosen interface
	// is exactly what the user pinned an egress to prevent.
	//
	// The GUI is expected to raise a dialog offering three resolutions:
	// keep waiting on the pinned NIC, switch to auto-selection, or pick
	// a different interface by hand.
	EventEgressInterfaceLost = "event.egress_interface_lost"
	// EventPolicyBlocked is broadcast when the policy layer refuses an
	// AUTOMATIC connection (automation rule / default state) because the
	// tunnel's policies conflict with another tunnel — typically an
	// identical AllowedIPs prefix, which longest-prefix match cannot
	// break (policy principle 25).
	//
	// Automation never opens a dialog and never waits: it skips the
	// connect, logs it, and notifies through the tray. A manual connect
	// goes through a different path — the GUI asks the user with a
	// "Connect Anyway" confirmation instead (principle 24).
	EventPolicyBlocked = "event.policy_blocked"

	// EventDNSPathConflict is broadcast when a MANUAL connect is parked
	// because the tunnel asks to be the system's DNS resolve path while
	// another connected tunnel already is. The connect is held (not
	// refused) until the GUI answers with
	// MethodResolveDNSPathConflict — "turn the switch off and connect" or
	// "stop connecting". Automation never emits this: it has nobody to
	// answer, so it skips and notifies instead.
	EventDNSPathConflict = "event.dns_path_conflict"
	// EventAddressConflict is broadcast when the helper finds that another
	// client already holds one of our tunnel addresses on a different
	// adapter — the classic "two WireGuard clients running the same tunnel"
	// conflict (e.g. the official Windows WireGuard service client driving
	// the same .conf we manage). The GUI keeps an INTERACTIVE dialog up
	// naming the conflicting software/adapter and the tunnel's automation
	// state, offering "stop automation for that tunnel" or "keep trying".
	// Until the user answers, the tunnel's auto-connect is PAUSED (the
	// evaluation loop and the reconnect monitor both leave it alone); the
	// helper never forcibly disconnects or opts the tunnel out on its own
	// (per the "don't forcibly stop, hand it to the user" rule). Detected at
	// startup and on any connect attempt that hits the conflict; broadcast
	// once per pause — pending ones are pullable via
	// Tunnel.PendingAddressConflicts so a later GUI start still shows them.
	EventAddressConflict = "event.address_conflict"

	// EventSSIDUnavailable is broadcast when automation cannot judge an
	// SSID-conditioned rule because a Wi-Fi uplink is up but no SSID value
	// is available (data missing — not "SSID does not match"). The engine
	// fails closed for that tunnel (no Default-State override) and asks the
	// GUI to re-read the SSID: the GUI re-probes CoreWLAN, reports a fresh
	// value over MethodReportSSID, and the next evaluation resumes. The
	// helper edge-detects this so the GUI receives it once per blind episode,
	// not on every settle recheck.
	// ssid-blind 时广播：有 WiFi 链路但读不到 SSID（数据缺失，非“不匹配”）。
	// 引擎对该隧道 fail-closed，并请 GUI 重读 SSID：GUI 重新探测 CoreWLAN、
	// 经 MethodReportSSID 上报新值，下一次评估即可恢复。helper 做边沿检测，
	// 每个 blind 周期只通知一次，避免 settle 重查反复刷屏。
	EventSSIDUnavailable = "event.ssid_unavailable"
)

// PolicyBlockedPayload describes a refused automatic connection.
type PolicyBlockedPayload struct {
	Tunnel string `json:"tunnel"`
	// Reason is machine-readable: "route", "dns" or "protection".
	Reason string `json:"reason"`
	// Summary is a short human-readable explanation (English) intended
	// for the log and as a fallback in the notification body.
	Summary string `json:"summary"`
}

// EgressInterfaceLostPayload describes a lost pinned egress interface.
type EgressInterfaceLostPayload struct {
	Tunnel   string `json:"tunnel"`
	IfIndex  int    `json:"if_index"`
	IfName   string `json:"if_name"`
	LostUnix int64  `json:"lost_unix"`
	// Reason is a short machine-readable cause: "down" (NIC present but
	// link down), "missing" (interface no longer exists), or "invalid"
	// (resolved to the tunnel itself / unusable).
	Reason string `json:"reason"`
}

// CodedError is an error that carries a specific JSON-RPC error code.
// Handlers can return this to override the default ErrCodeAppError.
type CodedError struct {
	Code    int
	Message string
}

func (e *CodedError) Error() string { return e.Message }

// NewRequest creates a request with auto-serialized params.
func NewRequest(id uint64, method string, params interface{}) (*Request, error) {
	var raw json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	return &Request{JSONRPC: "2.0", ID: id, Method: method, Params: raw}, nil
}

// NewNotification creates a notification (no ID, no response expected).
func NewNotification(method string, params interface{}) (*Request, error) {
	req, err := NewRequest(0, method, params)
	if err != nil {
		return nil, err
	}
	return req, nil
}

// NewResponse creates a successful response.
func NewResponse(id uint64, result interface{}) (*Response, error) {
	var raw json.RawMessage
	if result != nil {
		b, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	return &Response{JSONRPC: "2.0", ID: id, Result: raw}, nil
}

// NewErrorResponse creates an error response.
func NewErrorResponse(id uint64, code int, message string) *Response {
	return &Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &Error{Code: code, Message: message},
	}
}

// IsNotification returns true if this is a notification (no ID).
func (r *Request) IsNotification() bool {
	return r.ID == 0
}
