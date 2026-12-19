package apiv1

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/0x2142/frigate-notify/config"
	"github.com/danielgtaylor/huma/v2/humatest"
)

func TestGetNotifState(t *testing.T) {
	_, api := humatest.New(t)

	Registerv1Routes(api)

	resp := api.Get("/api/v1/notif_state")

	if resp.Code != http.StatusOK {
		t.Error("Expected HTTP 200, got ", resp.Code)
	}
}

func TestPostNotifState(t *testing.T) {
	_, api := humatest.New(t)

	Registerv1Routes(api)

	resp := api.Post("/api/v1/notif_state", bytes.NewReader([]byte(`{"enabled": false}`)))

	if resp.Code != http.StatusAccepted {
		t.Error("Expected HTTP 202, got ", resp.Code)
	}
}

func TestPostNotifStateSnooze(t *testing.T) {
	defer setNotifState(true, 0)
	_, api := humatest.New(t)
	Registerv1Routes(api)

	resp := api.Post("/api/v1/notif_state", strings.NewReader(`{"enabled": false, "duration": 3600}`))
	if resp.Code != http.StatusAccepted || !strings.Contains(resp.Body.String(), "snoozed_until") {
		t.Errorf("Expected HTTP 202 with snoozed_until, got %v: %v", resp.Code, resp.Body)
	}

	// Enabling early cancels the snooze
	resp = api.Post("/api/v1/notif_state", strings.NewReader(`{"enabled": true}`))
	if resp.Code != http.StatusAccepted || strings.Contains(resp.Body.String(), "snoozed_until") {
		t.Errorf("Expected HTTP 202 without snoozed_until, got %v: %v", resp.Code, resp.Body)
	}

	for _, body := range []string{`{"enabled": true, "duration": 60}`, `{"enabled": false, "duration": -1}`} {
		if resp := api.Post("/api/v1/notif_state", strings.NewReader(body)); resp.Code != http.StatusUnprocessableEntity {
			t.Errorf("%v: Expected HTTP 422, got %v", body, resp.Code)
		}
	}
}

func TestSetNotifState(t *testing.T) {
	defer setNotifState(true, 0)
	enabled := func() bool {
		snoozeMu.Lock()
		defer snoozeMu.Unlock()
		return config.Internal.Status.Notifications.Enabled
	}

	setNotifState(false, 50*time.Millisecond)
	if enabled() {
		t.Error("Expected notifications to be disabled during snooze")
	}
	time.Sleep(250 * time.Millisecond)
	if !enabled() {
		t.Error("Expected notifications to be enabled after snooze")
	}

	// Disabling without a duration replaces an active snooze
	setNotifState(false, 50*time.Millisecond)
	setNotifState(false, 0)
	time.Sleep(250 * time.Millisecond)
	if enabled() {
		t.Error("Expected notifications to stay disabled after snooze was replaced")
	}
}
