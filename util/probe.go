package util

import (
	"errors"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

// DefaultProbePort is open on iPhones & iPads. Other devices normally refuse the connection,
// which still proves that they are on the network.
const DefaultProbePort = "62078"

// Winsock's equivalent of ECONNREFUSED, which the syscall package does not map
const wsaeConnRefused = syscall.Errno(10061)

// ProbeAddress converts a device from config, as host or host:port, to a dialable address
func ProbeAddress(device string) (string, error) {
	host, port, err := net.SplitHostPort(device)
	if err != nil {
		// No port included
		host, port = device, DefaultProbePort
	}
	if host == "" {
		return "", fmt.Errorf("missing IP address or hostname")
	}
	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		return "", fmt.Errorf("invalid port %q", port)
	}
	return net.JoinHostPort(host, port), nil
}

// HostResponds reports whether a host answers a TCP connection attempt.
// A refused connection counts, since only a reachable host can refuse it.
func HostResponds(address string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err == nil {
		conn.Close()
		return true
	}
	return isConnRefused(err)
}

func isConnRefused(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	return errno == syscall.ECONNREFUSED || (runtime.GOOS == "windows" && errno == wsaeConnRefused)
}
