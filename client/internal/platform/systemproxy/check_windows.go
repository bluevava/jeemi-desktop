package systemproxy

import (
	"context"
	"errors"
	"net"
	"strconv"
	"time"

	"golang.org/x/sys/windows"
	"jeemi/internal/platform/winauth"
	"jeemi/internal/runtimeconfig"
)

func checkLocal(ctx context.Context, address string) string {
	conn, err := (&net.Dialer{Timeout: 350 * time.Millisecond}).DialContext(ctx, "tcp", address)
	if err == nil {
		conn.Close()
		return "ready"
	}
	if errors.Is(err, windows.WSAECONNREFUSED) {
		return "refused"
	}
	return "unknown"
}

func (b windowsBackend) inspectConnection(ctx context.Context, p runtimeconfig.Preferences, r *NetworkReport) uint16 {
	current, err := b.Capture(ctx)
	if err != nil {
		r.PAC, r.Proxy = "unknown", "unknown"
		return 0
	}
	pac, regErr := b.hasPAC()
	matches, script, detect, queryErr := connectionSettings(current)
	switch {
	case pac || script:
		r.PAC = "configured"
	case regErr != nil || queryErr != nil:
		r.PAC = "unknown"
	case detect:
		r.PAC = "auto"
	default:
		r.PAC = "off"
	}
	if queryErr == nil && !matches {
		r.Proxy = "mismatch"
		return 0
	}
	var port uint16
	r.Proxy, port = inspectProxy(ctx, current, p, winauth.TCPPortUnused)
	return port
}

func (*serviceController) CheckNetwork(ctx context.Context, p runtimeconfig.Preferences, r NetworkReport, manual, repair bool) NetworkReport {
	b := windowsBackend{}
	r.Listener = checkLocal(ctx, net.JoinHostPort("127.0.0.1", strconv.Itoa(p.ListenPort)))
	if addr := localDNSAddress(p); addr != "" {
		r.DNS = checkLocal(ctx, addr)
	} else if p.DNSEnabled {
		r.DNS = "custom"
	} else {
		r.DNS = "off"
	}
	stale := b.inspectConnection(ctx, p, &r)
	if repair && ctx.Err() == nil {
		if manual || p.ProxyMode == runtimeconfig.ProxyModeTUN || r.Proxy == "mismatch" {
			if b.Notify(ctx) != nil {
				r.Refresh = "failed"
			} else {
				r.Refresh = "done"
				if r.Proxy == "mismatch" {
					stale = b.inspectConnection(ctx, p, &r)
				}
			}
		}
		if r.canRedirect(p) && stale != 0 && b.automaticAllowed() {
			reply, err := winauth.Call(ctx, winauth.Request{Operation: "guard-tun", Preferences: &p, StalePort: stale})
			if err != nil {
				r.Proxy = "repairFailed"
			} else if reply.Redirected {
				r.Proxy = "redirected"
				if b.Notify(ctx) != nil {
					r.Refresh = "failed"
				}
			}
		}
		if manual {
			r.Cache = "failed"
			flush := windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache")
			if flush.Find() == nil {
				if ok, _, _ := flush.Call(); ok != 0 {
					r.Cache = "done"
				}
			}
		}
	}
	if manual && ctx.Err() == nil {
		testConnection(ctx, p, &r, tunDialer)
	}
	return r
}
