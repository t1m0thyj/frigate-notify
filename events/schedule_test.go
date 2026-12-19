package events

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"

	"github.com/0x2142/frigate-notify/config"
	"github.com/0x2142/frigate-notify/models"
)

func at(t *testing.T, clock string) time.Time {
	t.Helper()
	parsed, err := time.Parse("15:04:05", clock)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// Loads from YAML to also verify that unquoted times are parsed as strings
func TestScheduledMode(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "config.yml")
	err := os.WriteFile(configFile, []byte(`
alerts:
  schedule:
    - cameras: [cam_a, cam_b]
      start: 07:00
      end: 22:00
      presence: home
      mode: disarmed
    - cameras: [cam_a, cam_b]
      mode: armed
    - cameras: [cam_c]
      mode: Disarmed
`), 0600)
	if err != nil {
		t.Fatal(err)
	}
	k := koanf.New(".")
	if err := k.Load(file.Provider(configFile), yaml.Parser()); err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	if err := k.Unmarshal("", &cfg); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		camera, clock string
		away          bool
		want          string
	}{
		// Daytime depends on presence
		{"cam_a", "07:00:00", false, "disarmed"},
		{"cam_a", "07:00:00", true, "armed"},
		{"cam_b", "21:59:59", false, "disarmed"},
		{"cam_b", "21:59:59", true, "armed"},
		// Night is always armed
		{"cam_a", "06:59:59", false, "armed"},
		{"cam_b", "22:00:00", false, "armed"},
		{"cam_b", "22:00:00", true, "armed"},
		{"cam_c", "12:00:00", true, "disarmed"},
		{"unlisted", "12:00:00", false, ""},
	}
	for _, tt := range tests {
		if got := scheduledMode(cfg.Alerts.Schedule, tt.camera, tt.away, at(t, tt.clock)); got != tt.want {
			t.Errorf("%v at %v, away %v: Expected: %q, Got: %q", tt.camera, tt.clock, tt.away, tt.want, got)
		}
	}
}

func TestScheduledModeFirstMatchWins(t *testing.T) {
	schedule := []models.ScheduleEntry{
		{Cameras: []string{"doorbell"}, Mode: "armed"},
		{Presence: "away", Mode: "armed"},
		{Start: "22:00", End: "06:00", Mode: "disarmed"},
	}
	tests := []struct {
		camera, clock string
		away          bool
		want          string
	}{
		{"doorbell", "23:00:00", false, "armed"},
		{"other", "23:00:00", true, "armed"},
		{"other", "23:00:00", false, "disarmed"},
		{"other", "05:59:00", false, "disarmed"},
		{"other", "06:00:00", false, ""},
	}
	for _, tt := range tests {
		if got := scheduledMode(schedule, tt.camera, tt.away, at(t, tt.clock)); got != tt.want {
			t.Errorf("%v at %v, away %v: Expected: %q, Got: %q", tt.camera, tt.clock, tt.away, tt.want, got)
		}
	}
}

func TestQuietHoursInSchedule(t *testing.T) {
	alerts := models.Alerts{Schedule: []models.ScheduleEntry{{Cameras: []string{"cam_a"}, Mode: "armed"}}}

	// No quiet hours should not disarm all day
	if got := scheduledMode(activeSchedule(alerts), "cam_a", false, at(t, "23:00:00")); got != "armed" {
		t.Errorf("Expected armed without quiet hours, Got: %q", got)
	}

	alerts.Quiet = models.Quiet{Start: "22:00", End: "6:00"}
	tests := []struct{ camera, clock, want string }{
		{"cam_a", "21:59:59", "armed"},
		{"cam_a", "23:00:00", "disarmed"},
		{"other", "05:59:59", "disarmed"},
		{"other", "06:00:00", ""},
	}
	for _, tt := range tests {
		if got := scheduledMode(activeSchedule(alerts), tt.camera, true, at(t, tt.clock)); got != tt.want {
			t.Errorf("%v at %v: Expected: %q, Got: %q", tt.camera, tt.clock, tt.want, got)
		}
	}
	// Config must not be modified, otherwise quiet hours could be saved as a schedule entry
	if len(alerts.Schedule) != 1 {
		t.Errorf("Expected schedule to be unchanged, Got: %v", alerts.Schedule)
	}
}
