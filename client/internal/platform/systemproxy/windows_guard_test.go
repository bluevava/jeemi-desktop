package systemproxy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"jeemi/internal/runtimeconfig"
)

type memoryWindows struct {
	fakeBackend
	block      bool
	broken     bool
	concurrent bool
	writes     int
}

func (w *memoryWindows) automaticAllowed() bool { return !w.block }

func (w *memoryWindows) writeIfCurrent(_ context.Context, before, after snapshot) error {
	if w.concurrent {
		w.captured.ProxyServer = "new.user:9080"
	}
	if !sameManual(before, w.captured) {
		return errSettingsChanged
	}
	w.writes++
	w.captured.ProxyOverrideExists, w.captured.ProxyOverride = after.ProxyOverrideExists, after.ProxyOverride
	if w.broken {
		return errors.New("partial registry write")
	}
	w.captured = after
	return nil
}

func windowsFixture(t *testing.T) (*manager, *memoryWindows, runtimeconfig.Preferences) {
	t.Helper()
	w := &memoryWindows{}
	w.captured = snapshot{Backend: "windows", ProxyEnable: 1, ProxyEnableExists: true, ProxyServer: "http=127.0.0.1:7897;https=127.0.0.1:7897", ProxyServerExists: true, ProxyOverrideCaptured: true, ProxyOverrideExists: true, ProxyOverride: "office;<local>"}
	p := runtimeconfig.DefaultPreferences()
	p.ProxyMode = runtimeconfig.ProxyModeTUN
	return newManager(filepath.Join(t.TempDir(), "recovery.json"), w), w, p
}

func TestGuardedTUNRestoresOnlyOwnedEndpointOnCrash(t *testing.T) {
	ctx := context.Background()
	m, w, p := windowsFixture(t)
	original := w.captured
	ok, err := m.GuardTUN(ctx, p, func(port uint16) bool { return port == 7897 })
	if err != nil || !ok || w.captured.ProxyServer != "http=127.0.0.1:7890;https=127.0.0.1:7890" || !sameOverride(original, w.captured) || !sameEnable(original, w.captured) {
		t.Fatalf("guard %v %v %#v", ok, err, w.captured)
	}
	w.captured.ProxyOverride = "updated"
	w.captured.ProxyEnable = 0
	w.failNotify = true
	next := newManager(m.path, w)
	if err := next.Recover(ctx); err == nil {
		t.Fatal("lost the notification failure")
	}
	if _, err := os.Stat(m.path); err != nil {
		t.Fatal(err)
	}
	w.failNotify = false
	if err := next.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if !sameServer(original, w.captured) || w.captured.ProxyOverride != "updated" || w.captured.ProxyEnable != 0 {
		t.Fatalf("clobbered manual changes %+v", w.captured)
	}
	if _, err := os.Stat(m.path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("journal not removed")
	}
}

func TestGuardedTUNSkipsUncertainSettings(t *testing.T) {
	for _, v := range []string{"", "127.0.0.1:7890", "localhost:7897", "http://127.0.0.1:7897", "10.0.0.1:7897", "https=proxy.corp:8443", "user:pass@127.0.0.1:7897", "127.0.0.1:0", "127.0.0.1:0797", "127.0.0.1:99999", "http=127.0.0.1:7897;https=127.0.0.1:7898", "http=127.0.0.1:7897;ftp=127.0.0.1:7897", "http=127.0.0.1:7897;http=127.0.0.1:7897"} {
		m, w, p := windowsFixture(t)
		w.captured.ProxyServer = v
		ok, err := m.GuardTUN(context.Background(), p, func(uint16) bool { return true })
		if err != nil || ok || w.writes != 0 {
			t.Fatalf("modified %q", v)
		}
	}
	for _, kind := range []string{"pac", "listening", "disabled", "manualRoute", "notMixed", "race"} {
		m, w, p := windowsFixture(t)
		switch kind {
		case "pac":
			w.block = true
		case "disabled":
			w.captured.ProxyEnable = 0
		case "manualRoute":
			p.TUNAutoRoute = false
		case "notMixed":
			p.ListenerType = runtimeconfig.ListenerTypeHTTP
		case "race":
			w.concurrent = true
		}
		ok, err := m.GuardTUN(context.Background(), p, func(uint16) bool { return kind != "listening" })
		if ok || w.writes != 0 || (err != nil) != (kind == "race") {
			t.Errorf("%s: %t, %v", kind, ok, err)
		}
		if _, err := os.Stat(m.path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unowned journal remains")
		}
	}
}

func TestWindowsManualRecoveryPreservesEditsAndAbsentValues(t *testing.T) {
	for _, change := range []string{"none", "endpoint", "override", "disable", "failure"} {
		t.Run(change, func(t *testing.T) {
			m, w, p := windowsFixture(t)
			w.captured = snapshot{Backend: "windows", ProxyOverrideCaptured: true}
			if change == "disable" {
				w.captured.ProxyEnableExists = true
				w.captured.ProxyEnable = 1
				w.captured.ProxyServerExists = true
				w.captured.ProxyServer = "corp:3128"
			}
			original := w.captured
			p.ProxyMode = runtimeconfig.ProxyModeSystemProxy
			w.broken = change == "failure"
			err := m.Apply(context.Background(), p)
			if (err != nil) != w.broken {
				t.Fatalf("apply returned %v", err)
			}
			w.broken = false
			switch change {
			case "endpoint":
				w.captured.ProxyServer = "new:2345"
				original.ProxyServerExists, original.ProxyServer = true, w.captured.ProxyServer
				original.ProxyEnableExists, original.ProxyEnable = true, 1
			case "override":
				w.captured.ProxyOverride = "new"
				original.ProxyOverrideExists, original.ProxyOverride = true, "new"
			case "disable":
				w.captured.ProxyEnable = 0
				original.ProxyEnable = 0
			}
			if err := m.Restore(context.Background()); err != nil {
				t.Fatal(err)
			}
			if !sameManual(original, w.captured) {
				t.Fatalf("got %+v want %+v", w.captured, original)
			}
		})
	}
}

func TestWindowsCheckRequiresRepeatedAbsenceAndHealthyTUN(t *testing.T) {
	_, w, p := windowsFixture(t)
	for _, steps := range [][]bool{{false}, {true, false}, {true, true}} {
		n := 0
		kind, port := inspectProxy(context.Background(), w.captured, p, func(port uint16) bool {
			if port != 7897 {
				t.Fatal("unexpected address")
			}
			n++
			return steps[n-1]
		})
		if n != len(steps) || (port != 0) != (kind == "stale") || (kind == "stale") != steps[n-1] {
			t.Errorf("checks %v: %s, %d", steps, kind, port)
		}
	}
	base := NetworkReport{Proxy: "stale", PAC: "off", Adapter: "ready", Route: "ready", Listener: "ready"}
	if !base.canRedirect(p) {
		t.Fatal("confirmed absence ignored")
	}
	for _, field := range []string{"PAC", "route", "listener", "adapter", "proxy", "refresh", "mismatch"} {
		r := base
		switch field {
		case "PAC":
			r.PAC = "configured"
		case "route":
			r.Route = "different"
		case "listener":
			r.Listener = "refused"
		case "adapter":
			r.Adapter = "down"
		case "proxy":
			r.Proxy = "other"
		case "refresh":
			r.Refresh = "failed"
		case "mismatch":
			r.Proxy = "mismatch"
		}
		if r.canRedirect(p) {
			t.Fatalf("unsafe recovery: %s", field)
		}
	}
	p.DNSListen = "192.168.1.1:53"
	if localDNSAddress(p) != "" {
		t.Fatal("automatic LAN probe")
	}
	p.DNSListen = "0.0.0.0:1053"
	if got := localDNSAddress(p); got != "127.0.0.1:1053" {
		t.Fatal(got)
	}
	p.DNSEnabled = false
	if localDNSAddress(p) != "" {
		t.Fatal("disabled DNS probe")
	}
}
