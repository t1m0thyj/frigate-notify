package apiv1

import (
	"context"
	"sync"
	"time"

	"github.com/0x2142/frigate-notify/config"
	"github.com/danielgtaylor/huma/v2"
	"github.com/rs/zerolog/log"
)

type NotifStateInput struct {
	Body struct {
		Enabled  bool `json:"enabled" enum:"true,false" doc:"Set state of notifications" required:"true"`
		Duration int  `json:"duration,omitempty" minimum:"1" maximum:"10000000" example:"3600" doc:"Seconds until notifications are enabled again. Only valid when enabled is false. Stays disabled if not set"`
	}
}

type NotifStateOutput struct {
	Body struct {
		Enabled      bool       `json:"enabled" enum:"true,false" doc:"Frigate-Notify enabled for notifications" default:"true"`
		SnoozedUntil *time.Time `json:"snoozed_until,omitempty" doc:"Time when notifications will be enabled again, if snoozed"`
	}
}

// snoozeTimer enables notifications again after a snooze. It is nil if not snoozed.
var (
	snoozeMu    sync.Mutex
	snoozeTimer *time.Timer
)

// setNotifState enables or disables notifications, replacing any active snooze.
// If disabled with a duration, notifications are enabled again once it has passed.
func setNotifState(enabled bool, duration time.Duration) {
	snoozeMu.Lock()
	defer snoozeMu.Unlock()

	if snoozeTimer != nil {
		snoozeTimer.Stop()
		snoozeTimer = nil
	}
	state := &config.Internal.Status.Notifications
	state.Enabled = enabled
	state.SnoozedUntil = nil
	if enabled || duration <= 0 {
		return
	}

	until := time.Now().Add(duration)
	state.SnoozedUntil = &until
	var timer *time.Timer
	timer = time.AfterFunc(duration, func() {
		snoozeMu.Lock()
		defer snoozeMu.Unlock()
		// Ignore if state was changed while this timer was firing
		if snoozeTimer != timer {
			return
		}
		snoozeTimer = nil
		state.Enabled = true
		state.SnoozedUntil = nil
		log.Info().Msg("Snooze ended - Notifications enabled")
	})
	snoozeTimer = timer
}

// GetNotifState returns whether app is enabled for sending notifications or not
func GetNotifState(ctx context.Context, input *struct{}) (*NotifStateOutput, error) {
	log.Trace().
		Str("uri", V1_PREFIX+"/notif_state").
		Str("method", "GET").
		Msg("Received API request")

	resp := &NotifStateOutput{}
	resp.Body.Enabled = config.Internal.Status.Notifications.Enabled
	resp.Body.SnoozedUntil = config.Internal.Status.Notifications.SnoozedUntil

	log.Trace().
		Str("uri", V1_PREFIX+"/notif_state").
		Interface("response_json", resp.Body).
		Msg("Sent API response")

	return resp, nil
}

// PostNotifState updates state to enable or disable app notifications
func PostNotifState(ctx context.Context, input *NotifStateInput) (*NotifStateOutput, error) {
	log.Trace().
		Str("uri", V1_PREFIX+"/notif_state").
		Str("method", "POST").
		Msg("Received API request")

	if input.Body.Enabled && input.Body.Duration > 0 {
		return nil, huma.Error422UnprocessableEntity("duration can only be set when enabled is false")
	}
	setNotifState(input.Body.Enabled, time.Duration(input.Body.Duration)*time.Second)

	log.Debug().
		Bool("state", input.Body.Enabled).
		Int("duration", input.Body.Duration).
		Msg("App state changed via API")

	resp := &NotifStateOutput{}
	resp.Body.Enabled = config.Internal.Status.Notifications.Enabled
	resp.Body.SnoozedUntil = config.Internal.Status.Notifications.SnoozedUntil

	log.Trace().
		Str("uri", V1_PREFIX+"/notif_state").
		//Interface("response_json", resp.Body).
		Msg("Sent API response")

	return resp, nil
}
