// Package presence tracks whether anyone is home, based on devices answering on the network
package presence

import (
	"sync"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/0x2142/frigate-notify/config"
	"github.com/0x2142/frigate-notify/models"
	"github.com/0x2142/frigate-notify/util"
)

const (
	probeTimeout    = 5 * time.Second
	defaultInterval = 30 * time.Second
)

// tracker records when any device was last seen on the network.
// History is kept in memory & resets when the application restarts.
type tracker struct {
	mu       sync.Mutex
	lastSeen time.Time
}

var devices tracker

// Start checks for devices once, so that presence is known before any events are processed,
// then keeps checking in the background. Settings are re-read each time to allow config reloads.
func Start() {
	check()
	go func() {
		for {
			interval := time.Duration(config.ConfigData.Presence.Interval) * time.Second
			if interval <= 0 {
				interval = defaultInterval
			}
			time.Sleep(interval)
			check()
		}
	}()
}

// IsAway returns true if no device has been seen within the configured away_after period
func IsAway() bool {
	return devices.isAwayAt(config.ConfigData.Presence, time.Now())
}

func check() {
	settings := config.ConfigData.Presence
	if len(settings.Devices) == 0 {
		config.Internal.Status.Presence = "n/a"
		return
	}

	if anyDeviceResponds(settings.Devices) {
		devices.seenAt(time.Now())
	}

	status := "home"
	if devices.isAwayAt(settings, time.Now()) {
		status = "away"
	}
	if status != config.Internal.Status.Presence {
		log.Info().Msgf("Presence changed: %v", status)
		config.Internal.Status.Presence = status
	}
}

func anyDeviceResponds(deviceList []string) bool {
	for _, device := range deviceList {
		address, err := util.ProbeAddress(device)
		if err != nil {
			log.Warn().Err(err).Str("device", device).Msg("Unable to check presence device")
			continue
		}
		responds := util.HostResponds(address, probeTimeout)
		log.Debug().
			Str("device", address).
			Bool("responds", responds).
			Msg("Checked presence device")
		if responds {
			return true
		}
	}
	return false
}

func (t *tracker) seenAt(now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lastSeen = now
}

// isAwayAt treats devices that were never seen as away, so a misconfigured or unreachable
// device results in extra notifications rather than missed ones.
func (t *tracker) isAwayAt(settings models.Presence, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lastSeen.IsZero() || now.Sub(t.lastSeen) >= time.Duration(settings.AwayAfter)*time.Second
}
