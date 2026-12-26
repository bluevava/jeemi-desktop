//go:build darwin

package daemon

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"

	"jeemi/internal/offline"
	"jeemi/internal/platform/macnetwork"
)

// The reader is the existing signed helper re-executed without privileges.
// There is no path, command, version or digest supplied through IPC.
func OfflineCoreCommand() error {
	pin, err := offline.Embedded()
	if os.Getuid() < 500 || os.Geteuid() != os.Getuid() || err != nil || pin == nil {
		return macnetwork.Failure("unsafe_path")
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return macnetwork.Failure("unsafe_path")
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	name := filepath.Join("Library/Application Support/jeemi_data/core/mihomo", pin.CoreVersion, pin.Target, "mihomo")
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() != pin.MacBinary.Size {
		return macnetwork.Failure("core_unverified")
	}
	file, err := root.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return macnetwork.Failure("unsafe_path")
	}
	n, err := io.Copy(os.Stdout, io.LimitReader(file, pin.MacBinary.Size+1))
	if err != nil || n != pin.MacBinary.Size {
		return macnetwork.Failure("core_unverified")
	}
	return nil
}

func (c *protectedCores) installOfflineAsUser(ctx context.Context, uid uint32) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	child, _, err := accountCommand(ctx, uid, "--offline-core")
	if err != nil {
		return err
	}
	pipe, err := child.StdoutPipe()
	if err != nil {
		return err
	}
	if err = child.Start(); err != nil {
		return err
	}
	// Install only after hashing the private copy against the helper's pin.
	if err = c.manager.InstallPinnedMacBinary(ctx, pipe); err != nil {
		cancel()
		_ = child.Wait()
		return err
	}
	return child.Wait()
}
