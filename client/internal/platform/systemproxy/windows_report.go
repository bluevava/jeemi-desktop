package systemproxy

import (
	"context"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"jeemi/internal/runtimeconfig"
)

// NetworkReport is a generation-scoped, address-free set of observations.
// Explicit tests and local port readiness are deliberately separate.
type NetworkReport struct {
	Adapter  string `json:"adapter"`
	Route    string `json:"route"`
	Proxy    string `json:"proxy"`
	PAC      string `json:"pac"`
	Listener string `json:"listener"`
	DNS      string `json:"dns"`
	HTTPS    string `json:"https"`
	Refresh  string `json:"refresh"`
	Cache    string `json:"cache"`
	Retried  bool   `json:"retried"`
}

func (r NetworkReport) NeedsTUNRetry() bool {
	return r.Adapter == "absent" || r.Adapter == "down" || r.Adapter == "noAddress" || r.Route == "missing"
}

func inspectProxy(ctx context.Context, current snapshot, p runtimeconfig.Preferences, unused func(uint16) bool) (string, uint16) {
	if p.ProxyMode == runtimeconfig.ProxyModeSystemProxy {
		expected, _ := proxyServerValue(p.ListenerType, p.ListenPort)
		if current.ProxyEnable == 1 && current.ProxyServer == expected {
			return "managed", 0
		}
		return "changed", 0
	}
	if current.ProxyEnable != 1 {
		return "off", 0
	}
	port, ok := loopbackProxy(current.ProxyServer)
	if !ok {
		return "other", 0
	}
	if int(port) == p.ListenPort {
		return "local", 0
	}
	if !unused(port) {
		return "other", 0
	}
	select {
	case <-ctx.Done():
		return "unknown", 0
	case <-time.After(150 * time.Millisecond):
	}
	if !unused(port) {
		return "other", 0
	}
	return "stale", port
}

func (r NetworkReport) canRedirect(p runtimeconfig.Preferences) bool {
	return p.ProxyMode == runtimeconfig.ProxyModeTUN && p.TUNAutoRoute && p.ListenerType == runtimeconfig.ListenerTypeMixed &&
		r.Adapter == "ready" && r.Route == "ready" && (r.PAC == "off" || r.PAC == "auto") && r.Proxy == "stale" && r.Listener == "ready" && r.Refresh != "failed"
}

// Do not connect to a LAN address or a hostname from DNS settings during an
// automatic check. Unspecified bind addresses are reached over loopback.
func localDNSAddress(p runtimeconfig.Preferences) string {
	if !p.DNSEnabled {
		return ""
	}
	address := strings.TrimSpace(p.DNSListen)
	if strings.HasPrefix(address, ":") || strings.HasPrefix(address, "*:") {
		address = "127.0.0.1" + strings.TrimPrefix(address, "*")
	}
	ap, err := netip.ParseAddrPort(address)
	if err != nil || ap.Port() == 0 {
		return ""
	}
	if ap.Addr().IsUnspecified() {
		if ap.Addr().Is4() {
			return "127.0.0.1:" + strconv.Itoa(int(ap.Port()))
		}
		return "[::1]:" + strconv.Itoa(int(ap.Port()))
	}
	if ap.Addr().IsLoopback() {
		return ap.String()
	}
	return ""
}
