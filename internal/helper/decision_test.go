package helper

import (
	"net"
	"testing"

	"github.com/imonior/wireguide-plus/internal/wifi"
)

// TestEvaluateTunnelDecision pins the convergent decision core so the engine,
// reconnect monitor and preview cannot drift apart. Every gate (network
// known, automation-disabled, address-conflict pause, policy/DNS block,
// back-off, manual latch, default state) is exercised here.
func TestEvaluateTunnelDecision(t *testing.T) {
	known := wifi.NetworkContext{SSID: "Home", PhysicalIPs: []net.IP{net.ParseIP("10.0.0.1")}}
	unknown := wifi.NetworkContext{}

	cases := []struct {
		name string
		env  DecisionEnv
		want TunnelDecision
	}{
		{
			name: "unidentified network is unresolved",
			env:  DecisionEnv{HasPolicy: true, NetworkKnown: false, Ctx: unknown},
			want: TunnelDecision{Action: "unresolved", Reason: "network-unidentified", NetworkKnown: false, HasPolicy: true},
		},
		{
			name: "automation-disabled is exempt",
			env:  DecisionEnv{HasPolicy: true, NetworkKnown: true, Exempted: true, Ctx: known},
			want: TunnelDecision{Action: "", Reason: "automation-disabled", NetworkKnown: true, Exempted: true, HasPolicy: true},
		},
		{
			name: "address-conflict pause parks",
			env:  DecisionEnv{HasPolicy: true, NetworkKnown: true, Paused: true, Ctx: known},
			want: TunnelDecision{Action: "", Reason: "address-conflict-paused", NetworkKnown: true, Paused: true, HasPolicy: true},
		},
		{
			name: "default connect on a known network connects",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionConnect, NetworkKnown: true, Ctx: known},
			want: TunnelDecision{Action: "connect", NetworkKnown: true, HasPolicy: true, Desired: wifi.StateConnect},
		},
		{
			name: "default connect suppressed by manual-off latch",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionConnect, NetworkKnown: true, ManualOff: true, Ctx: known},
			want: TunnelDecision{Action: "skip-manual-off", Reason: "manual-off", NetworkKnown: true, HasPolicy: true, ManualOff: true, Desired: wifi.StateConnect},
		},
		{
			name: "connect blocked by policy",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionConnect, NetworkKnown: true, PolicyBlock: "traffic", Ctx: known},
			want: TunnelDecision{Action: "blocked", Blocked: true, BlockReason: "traffic", NetworkKnown: true, HasPolicy: true, Desired: wifi.StateConnect},
		},
		{
			name: "connect blocked by DNS resolve path",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionConnect, NetworkKnown: true, DNSBlock: true, Ctx: known},
			want: TunnelDecision{Action: "blocked", Blocked: true, BlockReason: "dns", NetworkKnown: true, HasPolicy: true, Desired: wifi.StateConnect},
		},
		{
			name: "connect deferred by back-off",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionConnect, NetworkKnown: true, BackingOff: true, Ctx: known},
			want: TunnelDecision{Action: "deferred", Reason: "back-off", NetworkKnown: true, HasPolicy: true, BackingOff: true, Desired: wifi.StateConnect},
		},
		{
			name: "default disconnect tears down an active tunnel",
			env:  DecisionEnv{HasPolicy: true, Default: wifi.ActionDisconnect, NetworkKnown: true, Active: true, Ctx: known},
			want: TunnelDecision{Action: "disconnect", NetworkKnown: true, HasPolicy: true, Desired: wifi.StateDisconnect},
		},
		{
			name: "no policy and no default is untouched",
			env:  DecisionEnv{HasPolicy: false, NetworkKnown: true, Ctx: known},
			want: TunnelDecision{Action: "", NetworkKnown: true, HasPolicy: false, Desired: wifi.StateUnmanaged},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateTunnelDecision(tc.env)
			if got.Action != tc.want.Action || got.Reason != tc.want.Reason ||
				got.Blocked != tc.want.Blocked || got.BlockReason != tc.want.BlockReason ||
				got.NetworkKnown != tc.want.NetworkKnown ||
				got.Exempted != tc.want.Exempted || got.Paused != tc.want.Paused ||
				got.ManualOff != tc.want.ManualOff || got.HasPolicy != tc.want.HasPolicy ||
				got.BackingOff != tc.want.BackingOff || got.Desired != tc.want.Desired {
				t.Errorf("evaluateTunnelDecision = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestEvaluateTunnelDecisionMatchedRule confirms a matching rule is surfaced
// for preview, so the editor and CLI can show which rule won.
func TestEvaluateTunnelDecisionMatchedRule(t *testing.T) {
	rule := wifi.Rule{When: []wifi.Condition{{Type: wifi.CondWiFi}}, Do: wifi.ActionConnect}
	env := DecisionEnv{
		HasPolicy:    true,
		Rules:        []wifi.Rule{rule},
		NetworkKnown: true,
		Ctx:          wifi.NetworkContext{SSID: "Home"},
	}
	got := evaluateTunnelDecision(env)
	if got.Action != "connect" {
		t.Fatalf("Action = %q, want connect", got.Action)
	}
	if got.MatchedRule == nil || got.MatchedRule.Do != wifi.ActionConnect {
		t.Errorf("MatchedRule = %+v, want the connect rule", got.MatchedRule)
	}
}

// TestSSIDReportStale pins the gateway-stamp fallback: a live GUI keeps its
// reported SSID authoritative across a gateway change; only a headless helper
// invalidates it.
// 固定网关戳记回退语义：GUI 在线时，网关变化不影响其上报的 SSID；
// 只有无 GUI 的 helper 才会据此判定 SSID 过期。
func TestSSIDReportStale(t *testing.T) {
	cases := []struct {
		name        string
		stampGW     string
		currentGW   string
		guiAttached bool
		want        bool
	}{
		{"live GUI keeps its SSID", "48:7d:2e:e6:84:6c", "52:54:00:25:1a:7d", true, false},
		{"headless helper drops a stale SSID", "48:7d:2e:e6:84:6c", "52:54:00:25:1a:7d", false, true},
		{"same gateway is fresh", "48:7d:2e:e6:84:6c", "48:7d:2e:e6:84:6c", false, false},
		{"empty stamp never invalidates", "", "52:54:00:25:1a:7d", false, false},
		{"unknown current gateway never invalidates", "48:7d:2e:e6:84:6c", "", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ssidReportStale(tc.stampGW, tc.currentGW, tc.guiAttached); got != tc.want {
				t.Errorf("ssidReportStale(%q, %q, %v) = %v, want %v",
					tc.stampGW, tc.currentGW, tc.guiAttached, got, tc.want)
			}
		})
	}
}

// TestEvaluateTunnelDecisionMismatchedSSIDUsesDefault reproduces TS451D:
// explicit SSID rules that do not match must not produce a disconnect, and
// the Default State of connect must win.
// 复现 TS451D：显式 SSID 规则都不匹配时不应产生 disconnect，
// default=connect 应当生效。
func TestEvaluateTunnelDecisionMismatchedSSIDUsesDefault(t *testing.T) {
	rules := []wifi.Rule{
		{When: []wifi.Condition{{Type: wifi.CondSSID, SSID: "Office-5G"}}, Do: wifi.ActionDisconnect},
		{When: []wifi.Condition{{Type: wifi.CondSSID, SSID: "Home-2.4G"}}, Do: wifi.ActionDisconnect},
	}
	ctx := wifi.NetworkContext{
		SSID:        "TS451D-Network",
		PhysicalIPs: []net.IP{net.ParseIP("10.20.20.20")},
		Interfaces:  []wifi.InterfaceInfo{{Name: "en0", IsWiFi: true, Active: true}},
	}
	env := DecisionEnv{
		HasPolicy:    true,
		Rules:        rules,
		Default:      wifi.ActionConnect,
		NetworkKnown: true,
		Ctx:          ctx,
	}
	got := evaluateTunnelDecision(env)
	if got.Action != "connect" || got.Desired != wifi.StateConnect {
		t.Fatalf("Action/Desired = %q/%v, want connect/%v", got.Action, got.Desired, wifi.StateConnect)
	}
	if got.MatchedRule != nil {
		t.Errorf("MatchedRule = %+v, want none", got.MatchedRule)
	}
}

// TestEvaluateTunnelDecisionSSIDBlindHolds pins the fail-closed rule: a live
// Wi-Fi uplink with no SSID value is DATA MISSING, so a tunnel whose rules
// depend on the SSID must be held — the Default State must not connect it.
// 固定 fail-closed：有 WiFi 链路但读不到 SSID 是“数据缺失”，依赖 SSID 的
// 隧道必须暂停，Default State 不得将其连接。
func TestEvaluateTunnelDecisionSSIDBlindHolds(t *testing.T) {
	rules := []wifi.Rule{
		{When: []wifi.Condition{{Type: wifi.CondSSID, SSID: "Office-5G"}}, Do: wifi.ActionDisconnect},
	}
	ctx := wifi.NetworkContext{
		PhysicalIPs: []net.IP{net.ParseIP("10.20.20.20")},
		Interfaces:  []wifi.InterfaceInfo{{Name: "en0", IsWiFi: true, Active: true}},
	}
	env := DecisionEnv{
		HasPolicy:    true,
		Rules:        rules,
		Default:      wifi.ActionConnect,
		NetworkKnown: true,
		SSIDBlind:    true,
		Ctx:          ctx,
	}
	got := evaluateTunnelDecision(env)
	if got.Action != "unresolved" || got.Reason != "ssid-blind" || !got.SSIDBlind {
		t.Fatalf("Action/Reason/SSIDBlind = %q/%q/%v, want unresolved/ssid-blind/true",
			got.Action, got.Reason, got.SSIDBlind)
	}
	if got.Desired != wifi.StateUnmanaged {
		t.Errorf("Desired = %v, want unmanaged (no policy evaluated)", got.Desired)
	}
}

// TestEvaluateTunnelDecisionWiredEmptySSIDUsesDefault pins the wired-only
// case: no active Wi-Fi interface means an empty SSID is a normal fact, not
// missing data. SSID conditions simply fail to match and default=connect wins.
// 固定纯有线场景：无活跃 WiFi 接口时空 SSID 是正常事实而非数据缺失；
// SSID 条件正常不匹配，default=connect 生效。
func TestEvaluateTunnelDecisionWiredEmptySSIDUsesDefault(t *testing.T) {
	rules := []wifi.Rule{
		{When: []wifi.Condition{{Type: wifi.CondSSID, SSID: "Office-5G"}}, Do: wifi.ActionDisconnect},
	}
	ctx := wifi.NetworkContext{
		PhysicalIPs: []net.IP{net.ParseIP("10.20.20.20")},
		Interfaces:  []wifi.InterfaceInfo{{Name: "Ethernet", IsWiFi: false, Active: true}},
	}
	if ssidBlind(rules, ctx) {
		t.Fatal("wired-only empty SSID must not be blind")
	}
	env := DecisionEnv{
		HasPolicy:    true,
		Rules:        rules,
		Default:      wifi.ActionConnect,
		NetworkKnown: true,
		SSIDBlind:    ssidBlind(rules, ctx),
		Ctx:          ctx,
	}
	got := evaluateTunnelDecision(env)
	if got.Action != "connect" || got.Desired != wifi.StateConnect {
		t.Fatalf("Action/Desired = %q/%v, want connect/%v", got.Action, got.Desired, wifi.StateConnect)
	}
}

// TestEvaluateTunnelDecisionUnknownSSIDWithWifiIsBlind pins ssidBlind()
// itself: a live Wi-Fi uplink + empty SSID + an SSID-conditioned rule is
// undecidable, while a subnet-only rule set stays decidable.
// 固定 ssidBlind() 本身：有 WiFi 链路 + 空 SSID + 依赖 SSID 的规则 → 不可判；
// 仅含子网条件的规则集仍可判。
func TestEvaluateTunnelDecisionUnknownSSIDWithWifiIsBlind(t *testing.T) {
	wifiCtx := wifi.NetworkContext{
		PhysicalIPs: []net.IP{net.ParseIP("10.20.20.20")},
		Interfaces:  []wifi.InterfaceInfo{{Name: "en0", IsWiFi: true, Active: true}},
	}
	ssidRules := []wifi.Rule{
		{When: []wifi.Condition{{Type: wifi.CondSSID, SSID: "Office-5G"}}, Do: wifi.ActionDisconnect},
	}
	if !ssidBlind(ssidRules, wifiCtx) {
		t.Error("SSID rule with live Wi-Fi and empty SSID must be blind")
	}
	subnetRules := []wifi.Rule{
		{When: []wifi.Condition{{Type: wifi.CondSubnet, Subnet: "10.20.20.0/24"}}, Do: wifi.ActionDisconnect},
	}
	if ssidBlind(subnetRules, wifiCtx) {
		t.Error("subnet-only rules must stay decidable when SSID is missing")
	}
}
