package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jeemi/internal/offline"
)

func TestPinnedMacCoreRequiresExactBinary(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			manager, err := NewVersionManager(VersionManagerOptions{DataDirectory: t.TempDir(), GOOS: "darwin", GOARCH: arch})
			if err != nil {
				t.Fatal(err)
			}
			body := make([]byte, 128)
			binary.LittleEndian.PutUint32(body, 0xfeedfacf)
			binary.LittleEndian.PutUint32(body[4:], map[string]uint32{"amd64": 0x01000007, "arm64": 0x0100000c}[arch])
			name, err := manager.target.AssetName("v1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			pin := &offline.Manifest{Target: manager.target.ID, CoreVersion: "v1.2.3", Core: offline.Asset{Name: name, SHA256: strings.Repeat("a", 64), Size: 123},
				MacBinary: offline.Asset{SHA256: fmt.Sprintf("%x", sha256.Sum256(body)), Size: int64(len(body))}}
			if err := manager.InstallPinnedMacBinary(t.Context(), bytes.NewReader(body)); err == nil {
				t.Fatal("unbound helper installed a local binary")
			}
			install := func(data []byte) error {
				return manager.installPinnedMacBinary(t.Context(), bytes.NewReader(data), pin)
			}
			changed := bytes.Clone(body)
			changed[80]++
			for _, data := range [][]byte{changed, body[:127], append(bytes.Clone(body), 0)} {
				if err := install(data); err == nil {
					t.Fatal("unverified stream installed")
				}
			}
			if err := install(body); err != nil {
				t.Fatal(err)
			}
			if err := install(body); err == nil {
				t.Fatal("replaced existing installation")
			}
			state, err := manager.State()
			if err != nil || len(state.InstalledVersions) != 1 || state.InstalledVersions[0].Source != InstallationSourceOfficial || state.InstalledVersions[0].BinarySHA256 != pin.MacBinary.SHA256 {
				t.Fatalf("%+v, %v", state, err)
			}
		})
	}
}

func TestOfflineCPUValidation(t *testing.T) {
	for _, goos := range []string{"windows", "linux", "darwin"} {
		for _, arch := range []string{"amd64", "arm64"} {
			t.Run(goos+"-"+arch, func(t *testing.T) {
				target, err := ResolvePlatformTarget(goos, arch)
				if err != nil {
					t.Fatal(err)
				}
				le := binary.LittleEndian
				body := make([]byte, 128)
				switch goos {
				case "windows":
					copy(body, "MZ")
					le.PutUint32(body[60:], 64)
					copy(body[64:], "PE\x00\x00")
					le.PutUint16(body[68:], 0x8664)
				case "linux":
					copy(body, "\x7fELF\x02\x01")
					le.PutUint16(body[18:], 62)
				case "darwin":
					le.PutUint32(body, 0xfeedfacf)
					le.PutUint32(body[4:], 0x01000007)
				}
				path := filepath.Join(t.TempDir(), "sample")
				if err := os.WriteFile(path, body, 0600); err != nil {
					t.Fatal(err)
				}
				pin := &offline.Manifest{MacBinary: offline.Asset{Size: 128, SHA256: strings.Repeat("a", 64)}}
				if err := verifyOfflineBinary(path, target, pin, 128, pin.MacBinary.SHA256); (err == nil) != (arch == "amd64") {
					t.Fatalf("unexpected CPU validation: %v", err)
				}
			})
		}
	}
}
