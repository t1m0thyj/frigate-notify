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
