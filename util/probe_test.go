package util

import (
	"net"
	"testing"
	"time"
)

func TestProbeAddress(t *testing.T) {
	tests := []struct {
		device  string
		want    string
		wantErr bool
	}{
		{device: "192.0.2.10", want: "192.0.2.10:62078"},
		{device: "192.0.2.10:8080", want: "192.0.2.10:8080"},
		{device: "phone.lan", want: "phone.lan:62078"},
		{device: "2001:db8::1", want: "[2001:db8::1]:62078"},
		{device: "", wantErr: true},
		{device: ":8080", wantErr: true},
		{device: "192.0.2.10:", wantErr: true},
		{device: "192.0.2.10:99999", wantErr: true},
	}
	for _, tt := range tests {
		got, err := ProbeAddress(tt.device)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("ProbeAddress(%q) = %q, %v; want %q, error: %v", tt.device, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestHostResponds(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()

	if !HostResponds(address, 5*time.Second) {
		t.Error("Expected host with open port to respond")
	}

	// Once closed, the host is still up but refuses the connection
	listener.Close()
	if !HostResponds(address, 5*time.Second) {
		t.Error("Expected host with closed port to respond")
	}

	if HostResponds("host.invalid:80", 5*time.Second) {
		t.Error("Expected unresolvable host to not respond")
	}
}
