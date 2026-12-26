//go:build windows

package winauth

import (
	"net"
	"testing"
)

func TestWindowsListenerAbsenceIncludesIPv6(t *testing.T) {
	for _, network := range []string{"tcp4", "tcp6"} {
		t.Run(network, func(t *testing.T) {
			address := "127.0.0.1:0"
			if network == "tcp6" {
				address = "[::1]:0"
			}
			l, err := net.Listen(network, address)
			if err != nil {
				t.Skip(err)
			}
			defer l.Close()
			port := uint16(l.Addr().(*net.TCPAddr).Port)
			if TCPPortUnused(port) {
				t.Fatal("open loopback listener considered stale")
			}
			l.Close()
			if !TCPPortUnused(port) {
				t.Skip("port occupied by another listener, or a listener table is unavailable")
			}
		})
	}
}
