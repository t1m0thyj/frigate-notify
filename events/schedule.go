package events

import (
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/0x2142/frigate-notify/config"
	"github.com/0x2142/frigate-notify/models"
	"github.com/0x2142/frigate-notify/presence"
)

// checkSchedule returns the mode that the alert schedule currently sets for a camera: armed, disarmed,
// or empty if no schedule entry applies. Notifications should only be dropped if disarmed.
func checkSchedule(id string, camera string) string {
	away := presence.IsAway()
	mode := scheduledMode(activeSchedule(config.ConfigData.Alerts), camera, away, time.Now())
	log.Trace().
		Str("id", id).
		Str("camera", camera).
		Bool("away", away).
		Str("mode", mode).
		Msg("Check alert schedule")

	if mode == "disarmed" {
		log.Info().
			Str("id", id).
			Str("camera", camera).
			Msg("Dropped - Camera is disarmed by schedule")
	}
	return mode
}

// activeSchedule returns all schedule entries, including the deprecated quiet setting.
// Quiet hours always took priority over other settings, so they are the first entry.
func activeSchedule(alerts models.Alerts) []models.ScheduleEntry {
	if alerts.Quiet.Start == "" && alerts.Quiet.End == "" {
		return alerts.Schedule
	}
	quiet := models.ScheduleEntry{Start: alerts.Quiet.Start, End: alerts.Quiet.End, Mode: "disarmed"}
	return append([]models.ScheduleEntry{quiet}, alerts.Schedule...)
}

// scheduledMode returns the mode of the first schedule entry matching camera, time, & presence
func scheduledMode(schedule []models.ScheduleEntry, camera string, away bool, now time.Time) string {
	currentPresence := "home"
	if away {
		currentPresence = "away"
	}
	for _, entry := range schedule {
		if len(entry.Cameras) > 0 && !slices.Contains(entry.Cameras, camera) {
			continue
		}
		if entry.Presence != "" && strings.ToLower(entry.Presence) != currentPresence {
			continue
		}
		if inTimeRange(entry.Start, entry.End, now) {
			return strings.ToLower(entry.Mode)
		}
	}
	return ""
}

// inTimeRange checks if time is from start up to, but not including, end. Range may span midnight.
func inTimeRange(start string, end string, now time.Time) bool {
	// No times set means all day
	if start == "" && end == "" {
		return true
	}
	startTime, startErr := time.Parse("15:04", start)
	endTime, endErr := time.Parse("15:04", end)
	if startErr != nil || endErr != nil {
		return false
	}

	startMin := startTime.Hour()*60 + startTime.Minute()
	endMin := endTime.Hour()*60 + endTime.Minute()
	nowMin := now.Hour()*60 + now.Minute()
	if endMin < startMin {
		return nowMin >= startMin || nowMin < endMin
	}
	return nowMin >= startMin && nowMin < endMin
}
