package util

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Repeated requests should reuse a single connection, whether or not certificates are verified
func TestHTTPConnectionReuse(t *testing.T) {
	originalTimeout, originalAttempts := HTTPTimeout, HTTPMaxAttempts
	defer func() { HTTPTimeout, HTTPMaxAttempts = originalTimeout, originalAttempts }()
	HTTPTimeout, HTTPMaxAttempts = 5, 1

	for _, insecure := range []bool{false, true} {
		var connections atomic.Int32
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("ok"))
		}))
		server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
			if state == http.StateNew {
				connections.Add(1)
			}
		}
		// Test server has a self-signed certificate
		if insecure {
			server.StartTLS()
		} else {
			server.Start()
		}

		for range 5 {
			if _, err := HTTPGet(server.URL, insecure, ""); err != nil {
				t.Fatalf("GET, insecure %v: %v", insecure, err)
			}
			if _, err := HTTPPost(server.URL, insecure, []byte("{}"), ""); err != nil {
				t.Fatalf("POST, insecure %v: %v", insecure, err)
			}
		}
		if got := connections.Load(); got != 1 {
			t.Errorf("Insecure %v: Expected 1 connection, Got: %v", insecure, got)
		}

		if insecure {
			if _, err := HTTPGet(server.URL, false, ""); err == nil {
				t.Error("Expected self-signed certificate to be rejected when insecure is false")
			}
		}
		server.Close()
	}
}

// Failed POST requests should stop after the configured attempts instead of panicking
func TestHTTPPostRetriesExhausted(t *testing.T) {
	originalTimeout, originalAttempts := HTTPTimeout, HTTPMaxAttempts
	defer func() { HTTPTimeout, HTTPMaxAttempts = originalTimeout, originalAttempts }()
	HTTPTimeout = 5

	// Server drops every connection without responding
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		conn, _, _ := w.(http.Hijacker).Hijack()
		conn.Close()
	}))
	defer server.Close()

	for _, attempts := range []int{0, 1, 2} {
		requests.Store(0)
		HTTPMaxAttempts = attempts
		if _, err := HTTPPost(server.URL, false, []byte("{}"), ""); err == nil {
			t.Errorf("Attempts %v: expected error, got nil", attempts)
		}
		expected := int32(max(attempts, 1))
		if got := requests.Load(); got != expected {
			t.Errorf("Attempts %v: expected %v request(s), got %v", attempts, expected, got)
		}
	}
}
