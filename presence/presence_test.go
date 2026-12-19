package presence

import (
	"net"
	"testing"
	"time"

	"github.com/0x2142/frigate-notify/config"
	"github.com/0x2142/frigate-notify/models"
)

func TestIsAwayAt(t *testing.T) {
	settings := models.Presence{AwayAfter: 600}
	now := time.Now()
	var devices tracker

	if !devices.isAwayAt(settings, now) {
		t.Error("Expected away when no device was ever seen")
	}

	devices.seenAt(now)
	if devices.isAwayAt(settings, now.Add(599*time.Second)) {
		t.Error("Expected home within away_after period")
	}
	if !devices.isAwayAt(settings, now.Add(600*time.Second)) {
		t.Error("Expected away once away_after period has passed")
	}

	devices.seenAt(now.Add(700 * time.Second))
	if devices.isAwayAt(settings, now.Add(701*time.Second)) {
		t.Error("Expected home immediately after device returns")
	}
}

func TestCheck(t *testing.T) {
	defer func() {
		config.ConfigData = config.Config{}
		config.Internal.Status.Presence = "n/a"
		devices = tracker{}
	}()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	check()
	if got := config.Internal.Status.Presence; got != "n/a" {
		t.Errorf("Expected n/a without devices, Got: %v", got)
	}

	config.ConfigData.Presence = models.Presence{Devices: []string{"host.invalid"}, AwayAfter: 600}
	check()
	if got := config.Internal.Status.Presence; got != "away" || !IsAway() {
		t.Errorf("Expected away when device does not respond, Got: %v", got)
	}

	// One responding device out of several is enough to be home
	config.ConfigData.Presence.Devices = []string{"host.invalid", listener.Addr().String()}
	check()
	if got := config.Internal.Status.Presence; got != "home" || IsAway() {
		t.Errorf("Expected home when any device responds, Got: %v", got)
	}
}
