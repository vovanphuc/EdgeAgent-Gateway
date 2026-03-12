package safety

import (
	"testing"

	"github.com/edgeagent/gateway/internal/domain"
)

func TestPolicyEngine_Evaluate(t *testing.T) {
	engine := NewPolicyEngine([]domain.PolicyRule{
		{ID: "1", ToolPattern: "*", DevicePattern: "*", Role: "admin", Effect: domain.EffectAllow, Priority: 100},
		{ID: "2", ToolPattern: "*.read", DevicePattern: "*", Role: "operator", Effect: domain.EffectAllow, Priority: 90},
		{ID: "3", ToolPattern: "device.*", DevicePattern: "*", Role: "operator", Effect: domain.EffectAllow, Priority: 90},
		{ID: "4", ToolPattern: "relay.set", DevicePattern: "*", Role: "operator", Effect: domain.EffectRequireApproval, Priority: 80},
		{ID: "5", ToolPattern: "*.read", DevicePattern: "*", Role: "viewer", Effect: domain.EffectAllow, Priority: 70},
		{ID: "6", ToolPattern: "device.*", DevicePattern: "*", Role: "viewer", Effect: domain.EffectAllow, Priority: 70},
		{ID: "7", ToolPattern: "*", DevicePattern: "*", Role: "*", Effect: domain.EffectDeny, Priority: 0},
	})

	tests := []struct {
		name     string
		tool     string
		device   string
		role     string
		expected domain.Effect
	}{
		{"admin can do anything", "relay.set", "relay-01", "admin", domain.EffectAllow},
		{"operator can read sensors", "sensor.read", "temp-01", "operator", domain.EffectAllow},
		{"operator relay needs approval", "relay.set", "relay-01", "operator", domain.EffectRequireApproval},
		{"operator can list devices", "device.list", "any", "operator", domain.EffectAllow},
		{"viewer can read sensors", "sensor.read", "temp-01", "viewer", domain.EffectAllow},
		{"viewer can list devices", "device.list", "any", "viewer", domain.EffectAllow},
		{"viewer cannot set relay", "relay.set", "relay-01", "viewer", domain.EffectDeny},
		{"viewer cannot publish mqtt", "mqtt.publish", "any", "viewer", domain.EffectDeny},
		{"unknown role denied", "sensor.read", "temp-01", "hacker", domain.EffectDeny},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := &domain.Action{
				ToolName: tt.tool,
				DeviceID: tt.device,
				Caller:   domain.CallerInfo{Role: tt.role},
			}
			effect, _, err := engine.Evaluate(action)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if effect != tt.expected {
				t.Errorf("got %s, want %s", effect, tt.expected)
			}
		})
	}
}

func TestMatchesGlob(t *testing.T) {
	tests := []struct {
		pattern string
		value   string
		want    bool
	}{
		{"*", "anything", true},
		{"sensor.*", "sensor.read", true},
		{"sensor.*", "relay.set", false},
		{"*.read", "sensor.read", true},
		{"*.read", "relay.set", false},
		{"relay.set", "relay.set", true},
		{"relay.set", "sensor.read", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.value, func(t *testing.T) {
			got := matchesGlob(tt.pattern, tt.value)
			if got != tt.want {
				t.Errorf("matchesGlob(%q, %q) = %v, want %v", tt.pattern, tt.value, got, tt.want)
			}
		})
	}
}
