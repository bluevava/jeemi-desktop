package application

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"jeemi/internal/core"
	"jeemi/internal/geodata"
	"jeemi/internal/offline"
	"jeemi/internal/platform/paths"
)

// PrepareOfflineInstall is invoked once by the primary startup gate, after
// workspace validation and before publishing the service or allowing imports.
// It must never be called from constructors, ordinary reads or OnStartup.
func (s *Service) PrepareOfflineInstall(ctx context.Context, root, workspace string) error {
	if !offline.Enabled() {
		return nil
	}
	fresh, err := emptyOfflineTarget(root, workspace)
	if err != nil || !fresh {
		return err
	}
	pin, folder, err := offline.Locate()
	if err != nil || pin == nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if err = installOffline(ctx, root, workspace, folder, pin, nil); err != nil {
		return err
	}
	s.refreshCoreStatus()
	return nil
}

// Missing or corrupt versions, non-default preferences, imported files and
// partially populated libraries belong to the user too. Never repair them
// implicitly by installing a different release.
func emptyOfflineTarget(root, workspace string) (bool, error) {
	if !filepath.IsAbs(root) || !filepath.IsAbs(workspace) {
		return false, errors.New("invalid offline target")
	}
	for _, p := range []string{
		filepath.Join(workspace, "settings.json"), filepath.Join(workspace, "geodata"),
		filepath.Join(root, "core", "mihomo"),
		filepath.Join(root, "settings.json"), filepath.Join(root, "geodata"),
	} {
		if _, err := os.Lstat(p); err == nil {
			return false, nil
		} else if !os.IsNotExist(err) {
			return false, err
		}
	}
	for _, dir := range []string{filepath.Join(root, "core"), filepath.Join(root, "runtime"), filepath.Join(root, "runtime", "mihomo")} {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false, errors.New("unsafe offline target")
		}
	}
	// mihomo scans its home case-insensitively, including legacy MMDB names.
	entries, err := os.ReadDir(filepath.Join(root, "runtime", "mihomo"))
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	for _, entry := range entries {
		switch strings.ToLower(entry.Name()) {
		case "geoip.metadb", "geoip.dat", "geosite.dat", "asn.mmdb", "country.mmdb", "geoip.db":
			return false, nil
		}
	}
	return true, nil
}

func installOffline(ctx context.Context, root, workspace, folder string, pin *offline.Manifest, validator geodata.Validator) error {
	fresh, err := emptyOfflineTarget(root, workspace)
	if err != nil || !fresh {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(root, ".offline-install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	// Use the same stores as online installation, but with an isolated data
	// root. No live revision or preference is visible during the probes.
	manager, err := core.NewVersionManager(core.VersionManagerOptions{DataDirectory: stage})
	if err != nil {
		return err
	}
	if err = manager.InstallOffline(ctx, folder, pin); err != nil {
		return err
	}
	selected, err := manager.Select(pin.CoreVersion)
	if err != nil {
		return err
	}
	if len(selected.InstalledVersions) != 1 || !selected.InstalledVersions[0].Selected {
		return errors.New("bundled core selection failed")
	}
	executable := selected.InstalledVersions[0].ExecutablePath
	geo, err := geodata.NewManager(geodata.ManagerOptions{DataDirectory: stage, Validator: validator})
	if err != nil {
		return err
	}
	assets := map[geodata.Kind]offline.Asset{
		geodata.KindGeoIPMMDB: pin.GeoIP, geodata.KindGeoSite: pin.GeoSite, geodata.KindASN: pin.ASN,
	}
	prefs := geodata.DefaultPreferences()
	for _, kind := range geodata.SelectedKinds(prefs) {
		if err = ctx.Err(); err != nil {
			return err
		}
		name, _ := geodata.CanonicalName(kind)
		source := filepath.Join(folder, name)
		if info, statErr := os.Lstat(source); statErr != nil || info.Size() != assets[kind].Size {
			return fmt.Errorf("invalid bundled GEO file %s", name)
		}
		if err = geo.ImportBundled(ctx, kind, source, executable, pin.CoreVersion, assets[kind].SHA256); err != nil {
			return err
		}
	}
	activation, err := geo.PrepareActivation(prefs)
	if err != nil {
		return err
	}
	if err = activation.Commit(); err != nil {
		return err
	}
	fresh, err = emptyOfflineTarget(root, workspace)
	if err != nil || !fresh {
		return err
	}
	runtimeDir, _ := paths.MihomoRuntimeDirectoryFromRoot(root)
	stageRuntime, _ := paths.MihomoRuntimeDirectoryFromRoot(stage)
	items := []offlineItem{
		{manager.CoreDirectory(), filepath.Join(root, "core", "mihomo")},
		{geo.Directory(), filepath.Join(workspace, "geodata")},
	}
	for _, kind := range geodata.SelectedKinds(prefs) {
		name, _ := geodata.CanonicalName(kind)
		items = append(items, offlineItem{filepath.Join(stageRuntime, name), filepath.Join(runtimeDir, name)})
	}
	// SelectedVersion is the final commit. No code writes default settings
	// into an existing user document.
	items = append(items, offlineItem{filepath.Join(stage, "settings.json"), filepath.Join(workspace, "settings.json")})
	return publishOffline(ctx, items)
}

type offlineItem struct{ source, target string }

func publishOffline(ctx context.Context, items []offlineItem) (err error) {
	var undo []func() error
	defer func() {
		if err != nil {
			for i := len(undo) - 1; i >= 0; i-- {
				err = errors.Join(err, undo[i]())
			}
		}
	}()
	for _, item := range items {
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(item.target), 0700); err != nil {
			return err
		}
		if _, statErr := os.Lstat(item.target); !os.IsNotExist(statErr) {
			return errors.New("offline target already exists")
		}
		// Stat through an open handle. On Windows a path-based FileInfo may
		// defer reading the file ID until SameFile, after the rename.
		handle, statErr := os.Open(item.source)
		if statErr != nil {
			return statErr
		}
		original, statErr := handle.Stat()
		closeErr := handle.Close()
		if statErr != nil || closeErr != nil {
			return errors.Join(statErr, closeErr)
		}
		if original.IsDir() {
			err = os.Rename(item.source, item.target)
		} else {
			// Link is an atomic create-if-absent. The private staging link is
			// removed with the candidate once publication finishes.
			err = os.Link(item.source, item.target)
		}
		if err != nil {
			return err
		}
		undo = append(undo, func() error {
			current, e := os.Lstat(item.target)
			if e != nil || !os.SameFile(current, original) {
				return errors.New("offline rollback target changed")
			}
			if original.IsDir() {
				return os.Rename(item.target, item.source)
			}
			return os.Remove(item.target)
		})
	}
	return nil
}
