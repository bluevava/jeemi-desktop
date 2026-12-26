// Package offline describes the resources bound to a public release.
// The linker supplies the trusted record. An adjacent file alone never
// authorizes a core, and development builds have no offline inputs.
package offline

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

var encoded string
var versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
var shaPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Asset struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type Manifest struct {
	Version     int    `json:"version"`
	Target      string `json:"target"`
	CoreVersion string `json:"coreVersion"`
	Core        Asset  `json:"core"`
	MacBinary   Asset  `json:"macBinary"`
	GeoIP       Asset  `json:"geoIP"`
	GeoSite     Asset  `json:"geoSite"`
	ASN         Asset  `json:"asn"`
}

func (a Asset) valid(limit int64) bool {
	return a.Size > 0 && a.Size <= limit && shaPattern.MatchString(a.SHA256)
}

func Enabled() bool { return encoded != "" }

func Embedded() (*Manifest, error) {
	return decode(encoded, runtime.GOOS+"-"+runtime.GOARCH)
}

func decode(pin, target string) (*Manifest, error) {
	if pin == "" {
		return nil, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(pin)
	var m Manifest
	if err != nil || len(data) > 8192 || json.Unmarshal(data, &m) != nil || m.Version != 1 || m.Target != target ||
		!versionPattern.MatchString(m.CoreVersion) || !m.Core.valid(256<<20) ||
		!filepath.IsLocal(m.Core.Name) || filepath.Base(m.Core.Name) != m.Core.Name ||
		!m.GeoIP.valid(192<<20) || !m.GeoSite.valid(192<<20) || !m.ASN.valid(192<<20) ||
		((target == "darwin-amd64" || target == "darwin-arm64") && !m.MacBinary.valid(128<<20)) {
		return nil, errors.New("invalid embedded offline manifest")
	}
	return &m, nil
}

func Directory(executable, goos string) string {
	dir := filepath.Dir(executable)
	if goos == "darwin" {
		dir = filepath.Join(filepath.Dir(dir), "Resources")
	}
	return filepath.Join(dir, "JeemiOffline")
}

// Locate only reads the expected application-relative folder. The slim package
// uses the same executable, without that folder.
func Locate() (*Manifest, string, error) {
	m, err := Embedded()
	if err != nil || m == nil {
		return nil, "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, "", err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return nil, "", err
	}
	return locate(Directory(exe, runtime.GOOS), m)
}

func locate(folder string, m *Manifest) (*Manifest, string, error) {
	info, err := os.Lstat(folder)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, "", errors.New("invalid offline directory")
	}
	data, _ := base64.RawURLEncoding.DecodeString(encoded)
	path := filepath.Join(folder, "manifest.json")
	info, err = os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
		return nil, "", errors.New("invalid offline manifest")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, int64(len(data)+1)))
	if err != nil || !bytes.Equal(data, raw) {
		return nil, "", errors.New("offline manifest mismatch")
	}
	return m, folder, nil
}

// CopyVerified stages a bounded, non-link file and verifies the actual bytes
// that will be passed to the installer. Never parse a user-supplied archive
// before its hash matches the release record.
func CopyVerified(ctx context.Context, directory, name, destination string, expected Asset) error {
	if !expected.valid(256<<20) || !filepath.IsLocal(name) || filepath.Base(name) != name {
		return errors.New("invalid offline asset")
	}
	path := filepath.Join(directory, name)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != expected.Size {
		return fmt.Errorf("invalid offline file %s", name)
	}
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	opened, err := src.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return errors.New("offline file changed")
	}
	dst, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	digest := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(dst, digest), io.LimitReader(contextReader{ctx, src}, expected.Size+1))
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil || n != expected.Size || hex.EncodeToString(digest.Sum(nil)) != expected.SHA256 {
		return fmt.Errorf("offline asset verification failed for %s", name)
	}
	return ctx.Err()
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}
