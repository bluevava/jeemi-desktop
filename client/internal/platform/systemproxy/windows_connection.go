package systemproxy

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"jeemi/internal/dnsquery"
	"jeemi/internal/runtimeconfig"
)

const checkHost = "www.gstatic.com"

type dialFunc func(context.Context, string, string) (net.Conn, error)

// Explicitly requested tests only. Same target as the node delay test, using
// the active listener or verified TUN path, never controller credentials,
// environment proxies, cookies, redirects or a fallback direct connection.
func testConnection(ctx context.Context, p runtimeconfig.Preferences, r *NetworkReport, tunDial dialFunc) {
	if addr := localDNSAddress(p); addr != "" && r.DNS == "ready" {
		dnsCtx, cancel := context.WithTimeout(ctx, 2300*time.Millisecond)
		// Go's default resolver can also satisfy a lookup from the hosts
		// file. Require an actual answer from this session's local listener.
		host, _, _ := net.SplitHostPort(addr)
		result := dnsquery.Query(dnsCtx, checkHost, host, "local", func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
		})
		cancel()
		r.DNS = "failed"
		for _, answer := range result.Records {
			if len(answer.Addresses) > 0 && answer.Error == "" {
				r.DNS = "resolved"
				break
			}
		}
	}
	t := &http.Transport{DisableKeepAlives: true}
	defer t.CloseIdleConnections()
	if p.ProxyMode == runtimeconfig.ProxyModeTUN {
		if r.Adapter != "ready" || r.Route == "missing" || tunDial == nil {
			r.HTTPS = "skipped"
			return
		}
		t.DialContext = tunDial
	} else {
		if r.Listener != "ready" || r.Proxy != "managed" {
			r.HTTPS = "skipped"
			return
		}
		scheme := "http"
		if p.ListenerType == runtimeconfig.ListenerTypeSOCKS {
			scheme = "socks5"
		}
		t.Proxy = http.ProxyURL(&url.URL{Scheme: scheme, Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(p.ListenPort))})
	}
	client := &http.Client{Transport: t, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+checkHost+"/generate_204", nil)
	resp, err := client.Do(req)
	r.HTTPS = "failed"
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusNoContent {
			r.HTTPS = "passed"
		}
	}
}
