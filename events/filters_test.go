package events

import (
	"testing"

	"github.com/0x2142/frigate-notify/config"
)

func TestNotificationsAllowed(t *testing.T) {
	originalEnabled := config.Internal.Status.Notifications.Enabled
	originalExclude := config.ConfigData.Frigate.Cameras.Exclude
	defer func() {
		config.Internal.Status.Notifications.Enabled = originalEnabled
		config.ConfigData.Frigate.Cameras.Exclude = originalExclude
	}()
	config.ConfigData.Frigate.Cameras.Exclude = []string{"garage"}

	tests := []struct {
		enabled  bool
		camera   string
		expected bool
	}{
		{true, "front_door", true},
		{true, "garage", false},
		{false, "front_door", false},
	}
	for _, tt := range tests {
		config.Internal.Status.Notifications.Enabled = tt.enabled
		if got := notificationsAllowed("id", tt.camera); got != tt.expected {
			t.Errorf("enabled=%v camera=%v: expected %v, got %v", tt.enabled, tt.camera, tt.expected, got)
		}
	}
}
