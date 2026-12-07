package helper

import (
	"testing"

	"github.com/imonior/wireguide-plus/internal/wifi"
)

// DecisionConnectAllowed is the convergent policy gate the reconnect monitor
// consults (formerly reconnectAllowed). This table pins the same decision
// invariants — most importantly the issue-3 case: a network flap (IP
// reconfig briefly dropping en0) must not let the blind "it was up, put it
// back" restore connect a tunnel whose policy says disconnect.
func TestReconnectAllowed(t *testing.T) {
	cases := []struct {
		name     string
		decision TunnelDecision
		want     bool
	}{
		{"no policy keeps legacy restore", TunnelDecision{HasPolicy: false, NetworkKnown: true}, true},
		{"policy disconnect blocks", TunnelDecision{HasPolicy: true, Desired: wifi.StateDisconnect, NetworkKnown: true}, false},
		{"policy connect allows", TunnelDecision{HasPolicy: true, Desired: wifi.StateConnect, NetworkKnown: true}, true},
		{"unmanaged with policy allows", TunnelDecision{HasPolicy: true, Desired: wifi.StateUnmanaged, NetworkKnown: true}, true},
		{"manual-on latch outranks disconnect policy", TunnelDecision{HasPolicy: true, Desired: wifi.StateDisconnect, ManualOn: true, NetworkKnown: true}, true},
		{"unidentified network blocks policy tunnels", TunnelDecision{HasPolicy: true, Desired: wifi.StateConnect, NetworkKnown: false}, false},
		{"unidentified network, no policy, still restores", TunnelDecision{HasPolicy: false, NetworkKnown: false}, true},
		{"ssid-blind blocks policy tunnel until re-read", TunnelDecision{HasPolicy: true, Desired: wifi.StateConnect, NetworkKnown: true, SSIDBlind: true}, false},
		{"ssid-blind, no policy, still restores", TunnelDecision{HasPolicy: false, NetworkKnown: true, SSIDBlind: true}, true},
		{"paused blocks even with connect policy", TunnelDecision{HasPolicy: true, Desired: wifi.StateConnect, Paused: true, NetworkKnown: true}, false},
		{"exempted blocks even with no policy", TunnelDecision{HasPolicy: false, Exempted: true, NetworkKnown: true}, false},
		{"manual-on cannot override pause", TunnelDecision{HasPolicy: true, Desired: wifi.StateConnect, ManualOn: true, Paused: true, NetworkKnown: true}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecisionConnectAllowed(tc.decision); got != tc.want {
				t.Errorf("DecisionConnectAllowed(%+v) = %v, want %v", tc.decision, got, tc.want)
			}
		})
	}
}
