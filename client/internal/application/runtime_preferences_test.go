package application

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	mihomoruntime "jeemi/internal/mihomo/runtime"
	"jeemi/internal/runtimeconfig"
)

func TestRestoreRuntimeDefaultsReplacesOnlyKnownRuntimeSettings(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings.json")
	raw := []byte(`{
		"runtime":{"proxyMode":"system_proxy","outboundMode":"direct","tunStack":"mixed",
			"listenPort":8999,"logLevel":"info","dnsNameservers":["192.0.2.1"],
			"dnsNameserverMerge":"override","lanBypassRules":[],"externalUIVersion":"v3.26.0",
			"futureOption":{"id":9007199254740993}},
		"mihomo":{"selectedVersion":"v1.19.34"},
		"subscriptions":{"selectorDensity":"small"},
		"geoData":{"geoIpMode":"dat"},
		"other":{"keep":true}
	}`)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := newTestService(root)
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.RuntimePreferences()
	if err != nil || before.FindProcessMode != "strict" || before.ListenPort != 8999 {
		t.Fatal("expected existing v1 preferences", err)
	}
	want := runtimeconfig.DefaultPreferences()
	saved, err := s.RestoreRuntimeDefaults()
	if err != nil || !reflect.DeepEqual(saved, want) {
		t.Fatalf("restore returned %+v, %v", saved, err)
	}
	reopened, err := newTestService(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.RuntimePreferences()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults were not persisted: %+v, %v", got, err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var original, updated map[string]json.RawMessage
	if json.Unmarshal(raw, &original) != nil || json.Unmarshal(contents, &updated) != nil {
		t.Fatal("invalid settings")
	}
	if !bytes.Contains(updated["runtime"], []byte("9007199254740993")) {
		t.Fatal("lost an unknown runtime option")
	}
	for key, value := range original {
		if key == "runtime" {
			continue
		}
		var compact bytes.Buffer
		if json.Compact(&compact, updated[key]) != nil || !bytes.Equal(value, compact.Bytes()) {
			t.Fatalf("reset changed %s", key)
		}
	}
}

func TestRestoreRuntimeDefaultsReconcilesWithoutStartingStoppedProxy(t *testing.T) {
	s, _, state := fallbackService(t)
	installPresetTestGeo(t, s)
	if _, err := s.RestoreRuntimeDefaults(); err != nil {
		t.Fatal(err)
	}
	view, err := s.RuntimeConfigurationText()
	if err != nil || view.SubscriptionID != state.SelectedSubscriptionID ||
		!strings.Contains(view.Contents, "geosite:cn") ||
		!strings.Contains(view.Contents, "https://dns.google/dns-query") {
		t.Fatal("reset did not refresh the selected resolved configuration", err)
	}
	source, err := s.SubscriptionText(state.SelectedSubscriptionID)
	if err != nil || source.Contents != fallbackFixture || s.runtimeManager.Status().State != mihomoruntime.StateStopped {
		t.Fatal("reset changed the subscription or started the proxy", err)
	}
}

func TestRestoreRuntimeDefaultsRejectsUnsupportedSettings(t *testing.T) {
	root := t.TempDir()
	s, err := newTestService(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "settings.json")
	original := []byte(`{"runtime":{"outboundMode":"future-policy"}}`)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RestoreRuntimeDefaults(); err == nil {
		t.Fatal("reset overwrote an unsupported policy")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, original) {
		t.Fatal("failed reset changed settings", err)
	}
}
