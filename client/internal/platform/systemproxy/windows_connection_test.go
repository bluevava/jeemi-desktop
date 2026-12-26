package systemproxy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"jeemi/internal/runtimeconfig"
)

func TestHTTPSCheckRequiresSelectedListenerOrTUNDialer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p := runtimeconfig.DefaultPreferences()
	p.DNSEnabled = false
	p.ProxyMode = runtimeconfig.ProxyModeTUN
	calls := 0
	stopDial := func(_ context.Context, network, address string) (net.Conn, error) {
		calls++
		if network != "tcp" || address != "www.gstatic.com:443" {
			t.Errorf("unexpected destination %q %q", network, address)
		}
		return nil, errors.New("unavailable")
	}
	r := NetworkReport{Adapter: "ready", Route: "missing"}
	testConnection(ctx, p, &r, stopDial)
	if calls != 0 || r.HTTPS != "skipped" {
		t.Fatal("attempted to bypass missing TUN")
	}
	r.Route = "ready"
	testConnection(ctx, p, &r, stopDial)
	if calls != 1 || r.HTTPS != "failed" {
		t.Fatal("failed TUN dial fell back to a direct connection")
	}

	requests := make(chan string, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.Host
		w.WriteHeader(http.StatusForbidden)
	}))
	defer proxy.Close()
	p.ProxyMode = runtimeconfig.ProxyModeSystemProxy
	p.ListenPort = proxy.Listener.Addr().(*net.TCPAddr).Port
	r = NetworkReport{Listener: "ready", Proxy: "changed"}
	testConnection(ctx, p, &r, nil)
	if len(requests) != 0 || r.HTTPS != "skipped" {
		t.Fatal("contacted unmanaged proxy")
	}
	r.Proxy = "managed"
	testConnection(ctx, p, &r, nil)
	if len(requests) != 1 || <-requests != "CONNECT www.gstatic.com:443" || r.HTTPS != "failed" {
		t.Fatal("unexpected proxy test request")
	}
}
