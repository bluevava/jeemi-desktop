package application

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"jeemi/internal/core"
	"jeemi/internal/geodata"
	"jeemi/internal/offline"
)

func offlineFixture(t *testing.T) (string, *offline.Manifest) {
	t.Helper()
	dir := t.TempDir()
	target, err := core.ResolvePlatformTarget(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	pin := &offline.Manifest{Version: 1, Target: target.ID, CoreVersion: "v1.2.3"}
	name, err := target.AssetName(pin.CoreVersion)
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) offline.Asset {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
		return offline.Asset{Name: name, Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	}
	// Synthetic executable headers only. No process or network is needed.
	data := make([]byte, 128)
	var buf bytes.Buffer
	le := binary.LittleEndian
	if runtime.GOOS == "windows" {
		copy(data, "MZ")
		le.PutUint32(data[60:], 64)
		copy(data[64:], "PE\x00\x00")
		le.PutUint16(data[68:], map[string]uint16{"amd64": 0x8664, "arm64": 0xaa64}[runtime.GOARCH])
		w := zip.NewWriter(&buf)
		item, err := w.Create("mihomo.exe")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = item.Write(data); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		if runtime.GOOS == "darwin" {
			le.PutUint32(data, 0xfeedfacf)
			le.PutUint32(data[4:], map[string]uint32{"amd64": 0x01000007, "arm64": 0x0100000c}[runtime.GOARCH])
			pin.MacBinary = offline.Asset{Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
		} else {
			copy(data, "\x7fELF\x02\x01")
			le.PutUint16(data[18:], map[string]uint16{"amd64": 62, "arm64": 183}[runtime.GOARCH])
		}
		w := gzip.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
	pin.Core = write(name, buf.Bytes())
	pin.GeoIP = write("geoip.metadb", []byte("country"))
	pin.GeoSite = write("GeoSite.dat", []byte("site"))
	pin.ASN = write("ASN.mmdb", []byte("asn"))
	return dir, pin
}

func TestFirstOfflineInstall(t *testing.T) {
	root := t.TempDir()
	ctx := t.Context()
	workspace, err := PrepareConfigurationWorkspace(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(root)
	if err != nil {
		t.Fatal(err)
	}
	if fresh, err := emptyOfflineTarget(root, workspace); err != nil || !fresh {
		t.Fatalf("not fresh after initialization: %v", err)
	}
	folder, pin := offlineFixture(t)
	if err = installOffline(ctx, root, workspace, folder, pin, presetGeoValidator{}); err != nil {
		t.Fatal(err)
	}
	state, err := service.versionManager.State()
	if err != nil || state.SelectedVersion != pin.CoreVersion || len(state.InstalledVersions) != 1 || !state.InstalledVersions[0].Selected {
		t.Fatalf("core: %+v %v", state, err)
	}
	prefs := geodata.DefaultPreferences()
	geo, err := service.geoDataManager.State(prefs)
	if err != nil || geo.RestartRequired {
		t.Fatalf("GEO: %+v %v", geo, err)
	}
	active := 0
	for _, asset := range geo.Assets {
		if !asset.Active {
			continue
		}
		active++
		if asset.Source != "bundle" || asset.PublisherVerified || asset.ValidatedCoreVersion != pin.CoreVersion || asset.ActiveSHA256 == "" || asset.Pending {
			t.Fatalf("wrong asset: %+v", asset)
		}
	}
	if active != 3 {
		t.Fatalf("GEO assets: %+v", geo)
	}
	if err = service.geoDataManager.ValidateActiveRequirements([]byte("rules:\n  - GEOSITE,cn,DIRECT\n  - GEOIP,cn,DIRECT\n  - IP-ASN,123,DIRECT\n"), prefs); err != nil {
		t.Fatal(err)
	}
	// An upgrade must not even open the new archive.
	pin.CoreVersion = "v9.9.9"
	if err = installOffline(ctx, root, workspace, "", pin, nil); err != nil {
		t.Fatal(err)
	}
	after, err := service.versionManager.State()
	if err != nil || after.SelectedVersion != state.SelectedVersion {
		t.Fatalf("changed selection: %+v %v", after, err)
	}
}

func TestOfflineKeepsExistingData(t *testing.T) {
	for _, name := range []string{
		"workspace/settings.json", "workspace/geodata/manifest.json", "settings.json",
		"geodata/revisions/private", "core/mihomo/unknown-custom/metadata.json",
		"runtime/mihomo/GeoIP.dat", "runtime/mihomo/GeoSite.dat", "runtime/mihomo/geoip.metadb",
		"runtime/mihomo/ASN.mmdb", "runtime/mihomo/Country.mmdb", "runtime/mihomo/geosite.DAT",
		"runtime/mihomo/GeoIP.db",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			workspace := filepath.Join(root, "workspace")
			path := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("user data"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := installOffline(t.Context(), root, workspace, "", nil, nil); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "user data" {
				t.Fatalf("overwrote %s", name)
			}
		})
	}
}

type rejectedOfflineGEO struct{}

func (rejectedOfflineGEO) Validate(context.Context, string, geodata.Kind, string) error {
	return errors.New("probe rejected")
}

func TestOfflineFailureLeavesNoInstall(t *testing.T) {
	for _, fault := range []string{"archive", "geo", "validator", "cancel"} {
		t.Run(fault, func(t *testing.T) {
			root := t.TempDir()
			workspace, err := PrepareConfigurationWorkspace(t.Context(), root)
			if err != nil {
				t.Fatal(err)
			}
			folder, pin := offlineFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var validator geodata.Validator = presetGeoValidator{}
			switch fault {
			case "archive":
				pin.Core.SHA256 = strings.Repeat("0", 64)
			case "geo":
				pin.ASN.SHA256 = strings.Repeat("0", 64)
			case "validator":
				validator = rejectedOfflineGEO{}
			case "cancel":
				cancel()
			}
			if err := installOffline(ctx, root, workspace, folder, pin, validator); err == nil {
				t.Fatal("invalid offline install accepted")
			}
			if fresh, err := emptyOfflineTarget(root, workspace); err != nil || !fresh {
				t.Fatalf("partial installation: %v", err)
			}
			if files, _ := filepath.Glob(filepath.Join(root, ".offline-install-*")); len(files) > 0 {
				t.Fatal(files)
			}
		})
	}
}

func TestOfflineRollbackOnCommitConflict(t *testing.T) {
	root := t.TempDir()
	from := filepath.Join(root, "staged")
	to := filepath.Join(root, "installed")
	if err := os.Mkdir(from, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "source")
	conflict := filepath.Join(root, "settings.json")
	for _, name := range []string{file, conflict} {
		if err := os.WriteFile(name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	linked := filepath.Join(root, "linked")
	err := publishOffline(t.Context(), []offlineItem{{from, to}, {file, linked}, {file, conflict}})
	if err == nil {
		t.Fatal("conflict ignored")
	}
	for _, name := range []string{to, linked} {
		if _, e := os.Stat(name); !os.IsNotExist(e) {
			t.Fatalf("failed to roll back %s: %v", name, err)
		}
	}
	if got, e := os.ReadFile(conflict); e != nil || string(got) != conflict {
		t.Fatal("conflict overwritten")
	}
}
