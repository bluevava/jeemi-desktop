package runtime

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"jeemi/internal/platform/systemproxy"
	"jeemi/internal/runtimeconfig"
)

type fakeWindowsNetwork struct {
	fakeSystemProxy
	readiness                 []string
	attempts, checks, repairs int
}

func (w *fakeWindowsNetwork) TUNReadiness(_ context.Context, _ runtimeconfig.Preferences) systemproxy.NetworkReport {
	i := min(w.attempts, len(w.readiness)-1)
	w.attempts++
	return systemproxy.NetworkReport{Adapter: "ready", Route: w.readiness[i]}
}
func (w *fakeWindowsNetwork) CheckNetwork(_ context.Context, _ runtimeconfig.Preferences, r systemproxy.NetworkReport, manual, repair bool) systemproxy.NetworkReport {
	w.checks++
	r.Listener = "ready"
	if manual {
		r.HTTPS = "passed"
		if repair {
			w.repairs++
			r.Cache = "done"
		}
	}
	return r
}

func withWindowsNetwork(t *testing.T, routes ...string) (*Manager, *fakeWindowsNetwork, *int) {
	t.Helper()
	w := &fakeWindowsNetwork{readiness: routes}
	httpClient := healthyHTTPClient()
	transport := httpClient.Transport
	patches := 0
	httpClient.Transport = transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method == http.MethodPatch && request.URL.Path == "/configs" {
			patches++
		}
		return transport.RoundTrip(request)
	})
	m, err := NewManager(Options{DataDirectory: filepath.Join(t.TempDir(), "data"), Driver: &fakeRuntimeDriver{}, SystemProxy: w,
		HTTPClient: httpClient, GOOS: "windows", ObserveTUN: func(context.Context, string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Stop(context.Background()) })
	return m, w, &patches
}

func TestWindowsTUNRetryAndManualNetworkSession(t *testing.T) {
	m, w, patches := withWindowsNetwork(t, "missing", "ready")
	ctx := context.Background()
	status, err := m.Start(ctx, runtimeRequest(t, runtimeconfig.ProxyModeTUN))
	if err != nil {
		t.Fatal(err)
	}
	if status.Network == nil || !status.Network.Retried || status.Network.HTTPS != "" || w.attempts != 2 || w.checks != 1 || *patches < 1 {
		t.Fatalf("unexpected activation %+v", status.Network)
	}
	status.Network.Route = "modified"
	if m.Status().Network.Route != "ready" {
		t.Fatal("shared mutable network status")
	}
	if err := m.CheckWindowsNetwork(ctx, "other", true); err == nil || w.checks != 1 {
		t.Fatal("accepted stale generation")
	}
	if err := m.CheckWindowsNetwork(ctx, status.GenerationID, false); err != nil || w.repairs != 0 || m.Status().Network.HTTPS != "passed" {
		t.Fatalf("test path: %v", err)
	}
	if err := m.CheckWindowsNetwork(ctx, status.GenerationID, true); err != nil || w.repairs != 1 || m.Status().Network.Cache != "done" {
		t.Fatalf("repair path: %v", err)
	}
	if _, err := m.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if m.Status().Network != nil || m.CheckWindowsNetwork(ctx, status.GenerationID, true) == nil || w.repairs != 1 {
		t.Fatal("retained stale diagnostics after stop")
	}
}

func TestWindowsFailedTUNRetryRollsBackToActiveGeneration(t *testing.T) {
	ctx := context.Background()
	m, w, _ := withWindowsNetwork(t, "missing", "missing")
	before, err := m.Start(ctx, runtimeRequest(t, runtimeconfig.ProxyModeSystemProxy))
	if err != nil {
		t.Fatal(err)
	}
	after, err := m.Start(ctx, runtimeRequest(t, runtimeconfig.ProxyModeTUN))
	if err == nil || after.State != StateRunning || after.GenerationID != before.GenerationID || !after.SystemProxy || after.Network == nil || after.Network.Route != "" || w.attempts != 2 || w.applied != 2 {
		t.Fatalf("old generation was not recovered: %v, attempts %d, proxy %d, state %s", err, w.attempts, w.applied, after.State)
	}
}

func TestWindowsTUNDoesNotResetOtherRoutes(t *testing.T) {
	for _, route := range []string{"different", "manual", "unknown"} {
		m, w, _ := withWindowsNetwork(t, route)
		status, err := m.Start(context.Background(), runtimeRequest(t, runtimeconfig.ProxyModeTUN))
		if err != nil || status.Network == nil || status.Network.Retried || w.attempts != 1 || status.Network.Route != route {
			t.Fatalf("route %s was overridden: %v", route, err)
		}
	}
}
