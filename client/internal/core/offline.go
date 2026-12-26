package core

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"

	"jeemi/internal/offline"
)

// InstallOffline is used only during first-install staging. The macOS helper
// instead receives an untrusted stream and has its own compiled binary pin.
func (m *VersionManager) InstallOffline(ctx context.Context, folder string, pin *offline.Manifest) error {
	m.operationMu.Lock()
	defer m.operationMu.Unlock()
	asset, err := m.offlineAsset(pin)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(m.coreDirectory, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(m.coreDirectory, ".offline-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	archive := filepath.Join(stage, "archive")
	if err = offline.CopyVerified(ctx, folder, asset.Name, archive, pin.Core); err != nil {
		return err
	}
	return m.installOfficial(ctx, archive, asset, nil, pin)
}

func (m *VersionManager) InstallPinnedMacBinary(ctx context.Context, source io.Reader) error {
	pin, err := offline.Embedded()
	if err != nil || pin == nil || m.target.OS != "darwin" || source == nil {
		return errors.New("no pinned macOS core")
	}
	return m.installPinnedMacBinary(ctx, source, pin)
}

func (m *VersionManager) installPinnedMacBinary(ctx context.Context, source io.Reader, pin *offline.Manifest) error {
	m.operationMu.Lock()
	defer m.operationMu.Unlock()
	asset, err := m.offlineAsset(pin)
	if err != nil {
		return err
	}
	return m.installOfficial(ctx, "", asset, io.LimitReader(source, pin.MacBinary.Size+1), pin)
}

func (m *VersionManager) offlineAsset(pin *offline.Manifest) (releaseAsset, error) {
	if pin == nil {
		return releaseAsset{}, errors.New("offline pin missing")
	}
	name, err := m.target.AssetName(pin.CoreVersion)
	if err != nil || pin.Target != m.target.ID || pin.Core.Name != name || !isSHA256(pin.Core.SHA256) {
		return releaseAsset{}, errors.New("offline core target mismatch")
	}
	return releaseAsset{Name: name, Version: pin.CoreVersion, SHA256: pin.Core.SHA256, Size: pin.Core.Size}, nil
}

// Check CPU as well as the executable magic before a bundled program is used
// for GEO probes. Archives are already authenticated by their pinned SHA-256.
func verifyOfflineBinary(path string, t PlatformTarget, pin *offline.Manifest, size int64, digest string) error {
	invalid := errors.New("invalid offline core architecture or digest")
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var header [64]byte
	if _, err = io.ReadFull(f, header[:]); err != nil {
		return invalid
	}
	le := binary.LittleEndian
	switch t.OS {
	case "windows":
		offset := int64(le.Uint32(header[60:]))
		var pe [6]byte
		if offset < 64 || offset > 1<<20 {
			return invalid
		}
		if _, err = f.ReadAt(pe[:], offset); err != nil || string(pe[:4]) != "PE\x00\x00" ||
			le.Uint16(pe[4:]) != map[string]uint16{"amd64": 0x8664, "arm64": 0xaa64}[t.Architecture] {
			return invalid
		}
	case "linux":
		if header[4] != 2 || header[5] != 1 || le.Uint16(header[18:]) != map[string]uint16{"amd64": 62, "arm64": 183}[t.Architecture] {
			return invalid
		}
	case "darwin":
		if le.Uint32(header[:]) != 0xfeedfacf || le.Uint32(header[4:]) != map[string]uint32{"amd64": 0x01000007, "arm64": 0x0100000c}[t.Architecture] ||
			size != pin.MacBinary.Size || digest != pin.MacBinary.SHA256 {
			return invalid
		}
	default:
		return invalid
	}
	return nil
}
