package offline

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineManifestBindingAndPackageLayout(t *testing.T) {
	a := Asset{Name: "core.gz", Size: 12, SHA256: strings.Repeat("a", 64)}
	m := Manifest{Version: 1, CoreVersion: "v1.2.3", Target: "darwin-arm64", Core: a, GeoSite: a, GeoIP: a, ASN: a, MacBinary: a}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	old := encoded
	t.Cleanup(func() { encoded = old })
	encoded = base64.RawURLEncoding.EncodeToString(data)
	if _, err = decode(encoded, "linux-arm64"); err == nil {
		t.Fatal("wrong target accepted")
	}
	pin, err := decode(encoded, m.Target)
	if err != nil || *pin != m {
		t.Fatal(err)
	}
	base := t.TempDir()
	for _, goos := range []string{"windows", "linux", "darwin"} {
		t.Run(goos, func(t *testing.T) {
			dir := filepath.Join(base, goos)
			exe := filepath.Join(dir, "Jeemi")
			folder := filepath.Join(dir, "JeemiOffline")
			if goos == "darwin" {
				exe = filepath.Join(dir, "Jeemi.app", "Contents", "MacOS", "Jeemi")
				folder = filepath.Join(dir, "Jeemi.app", "Contents", "Resources", "JeemiOffline")
			}
			if Directory(exe, goos) != folder {
				t.Fatal("unexpected payload location")
			}
			if p, _, err := locate(folder, pin); err != nil || p != nil {
				t.Fatal("slim package is not optional")
			}
			if err := os.MkdirAll(folder, 0700); err != nil {
				t.Fatal(err)
			}
			if _, _, err := locate(folder, pin); err == nil {
				t.Fatal("missing manifest accepted")
			}
			path := filepath.Join(folder, "manifest.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if p, dir, err := locate(folder, pin); err != nil || dir != folder || p != pin {
				t.Fatal(err)
			}
			tampered := strings.Replace(string(data), "v1.2.3", "v1.2.4", 1)
			if err := os.WriteFile(path, []byte(tampered), 0600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := locate(folder, pin); err == nil {
				t.Fatal("modified manifest accepted")
			}
		})
	}
	m.MacBinary = Asset{}
	raw, _ := json.Marshal(m)
	if _, err = decode(base64.RawURLEncoding.EncodeToString(raw), m.Target); err == nil {
		t.Fatal("missing helper pin accepted")
	}
	encoded = ""
	if p, _, err := Locate(); Enabled() || p != nil || err != nil {
		t.Fatal("development build must ignore adjacent files")
	}
}

func TestCopyVerified(t *testing.T) {
	root := t.TempDir()
	data := []byte("payload")
	a := Asset{Name: "core.gz", Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	if err := os.WriteFile(filepath.Join(root, a.Name), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := CopyVerified(t.Context(), root, a.Name, filepath.Join(root, "staged"), a); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"..", "../outside", a.Name} {
		if err := CopyVerified(t.Context(), root, name, filepath.Join(root, "staged"), a); err == nil {
			t.Fatal("invalid input or overwrite accepted")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := CopyVerified(ctx, root, a.Name, filepath.Join(root, "cancelled"), a); err == nil {
		t.Fatal("cancellation ignored")
	}
}
