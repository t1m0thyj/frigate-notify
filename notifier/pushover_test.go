package notifier

import (
	"testing"

	"github.com/0x2142/frigate-notify/models"
)

func TestPushoverPriority(t *testing.T) {
	high, normal := 1, 0
	tests := []struct {
		name          string
		armed         bool
		priority      int
		armedPriority *int
		want          int
	}{
		{"not set", true, -1, nil, -1},
		{"armed", true, 0, &high, 1},
		{"armed with zero priority", true, -1, &normal, 0},
		{"not armed by schedule", false, 0, &high, 0},
	}
	for _, tt := range tests {
		var event models.Event
		event.Extra.ArmedBySchedule = tt.armed
		profile := models.Pushover{Priority: tt.priority, ArmedPriority: tt.armedPriority}
		if got := pushoverPriority(profile, event); got != tt.want {
			t.Errorf("%v: Expected: %v, Got: %v", tt.name, tt.want, got)
		}
	}
}
