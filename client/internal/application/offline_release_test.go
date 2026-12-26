//go:build jeemi_release_test

package application

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"jeemi/internal/core"
	"jeemi/internal/geodata"
	mihomoruntime "jeemi/internal/mihomo/runtime"
	"jeemi/internal/offline"
)

// Enabled only by the release tool after checking the upstream assets.
// Exercise a fresh data root, with no credentials or real client state.
func TestPublicReleaseOfflineSnapshot(t *testing.T) {
	dir := os.Getenv("JEEMI_RELEASE_SNAPSHOT")
	data, err := base64.RawURLEncoding.DecodeString(os.Getenv("JEEMI_RELEASE_PIN"))
	var pin offline.Manifest
	if err != nil || !filepath.IsAbs(dir) || json.Unmarshal(data, &pin) != nil || pin.Version != 1 {
		t.Fatal("missing release snapshot")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	root := t.TempDir()
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" && pin.Target == "windows-arm64" {
		m, err := core.NewVersionManager(core.VersionManagerOptions{DataDirectory: root, GOOS: "windows", GOARCH: "arm64"})
		if err != nil {
			t.Fatal(err)
		}
		if err = m.InstallOffline(ctx, dir, &pin); err != nil {
			t.Fatal(err)
		}
		return
	}
	workspace, err := PrepareConfigurationWorkspace(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = installOffline(ctx, root, workspace, dir, &pin, nil); err != nil {
		t.Fatal(err)
	}
	state, err := service.versionManager.State()
	if err != nil || len(state.InstalledVersions) != 1 || state.SelectedVersion != pin.CoreVersion {
		t.Fatalf("failed to activate bundled core: %v", err)
	}
	geo, err := service.geoDataManager.State(geodata.DefaultPreferences())
	if err != nil || geo.RestartRequired {
		t.Fatalf("failed to activate bundled GEO: %v", err)
	}
	// Also exercise the default DNS categories with the three files together.
	path := filepath.Join(geo.RuntimeDirectory, "offline-test.yaml")
	const probe = "mode: rule\ngeodata-mode: false\ngeo-auto-update: false\nrules:\n  - GEOSITE,private,DIRECT\n  - GEOSITE,cn,DIRECT\n  - GEOIP,CN,DIRECT,no-resolve\n  - IP-ASN,4134,DIRECT,no-resolve\n  - MATCH,DIRECT\n"
	if err = os.WriteFile(path, []byte(probe), 0600); err != nil {
		t.Fatal(err)
	}
	if err = mihomoruntime.ValidateConfigurationAtHome(ctx, state.InstalledVersions[0].ExecutablePath, geo.RuntimeDirectory, path); err != nil {
		t.Fatal(err)
	}
}
