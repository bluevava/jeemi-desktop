package systemproxy

import (
	"context"
	"errors"

	"golang.org/x/sys/windows/registry"
)

// Check only whether a script is configured. Do not fetch it, resolve its host,
// pass its path to the UI, or change the automatic configuration flags.
func (b windowsBackend) hasPAC() (bool, error) {
	key, err := b.openKey(registry.QUERY_VALUE)
	if err != nil {
		return false, err
	}
	defer key.Close()
	n, _, err := key.GetValue("AutoConfigURL", nil)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return n > 2, err
}

func (b windowsBackend) automaticAllowed() bool {
	if pac, err := b.hasPAC(); err != nil || pac {
		return false
	}
	user, prefix := registry.CURRENT_USER, ""
	if b.SID != "" {
		user, prefix = registry.USERS, b.SID+`\`
	}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, user} {
		for _, path := range []string{`Software\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`, `Software\Policies\Microsoft\Internet Explorer\Control Panel`} {
			if root == user {
				path = prefix + path
			}
			key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
			if errors.Is(err, registry.ErrNotExist) {
				continue
			}
			if err != nil {
				return false
			}
			names, err := key.ReadValueNames(-1)
			key.Close()
			if err != nil || len(names) > 0 {
				return false
			}
		}
	}
	return true
}

func (b windowsBackend) writeIfCurrent(ctx context.Context, before, after snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key, err := b.openKey(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	actual, err := b.Capture(ctx)
	if err != nil {
		return err
	}
	if !sameManual(actual, before) {
		return errSettingsChanged
	}
	remove := func(name string) error {
		err := key.DeleteValue(name)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	setEnable := func() error {
		if !after.ProxyEnableExists {
			return remove("ProxyEnable")
		}
		return key.SetDWordValue("ProxyEnable", uint32(after.ProxyEnable))
	}
	setString := func(name, value string, exists bool) error {
		if !exists {
			return remove(name)
		}
		return key.SetStringValue(name, value)
	}
	// Enable last and disable first. A crash at any point can be unwound
	// without temporarily enabling an unrelated proxy.
	if !sameEnable(before, after) && after.ProxyEnable == 0 {
		if err := setEnable(); err != nil {
			return err
		}
	}
	if !sameOverride(before, after) {
		if err := setString("ProxyOverride", after.ProxyOverride, after.ProxyOverrideExists); err != nil {
			return err
		}
	}
	if !sameServer(before, after) {
		if err := setString("ProxyServer", after.ProxyServer, after.ProxyServerExists); err != nil {
			return err
		}
	}
	if !sameEnable(before, after) && after.ProxyEnable == 1 {
		if err := setEnable(); err != nil {
			return err
		}
	}
	got, err := b.Capture(ctx)
	if err != nil {
		return err
	}
	if !sameManual(got, after) {
		return errors.New("Windows proxy readback failed")
	}
	return nil
}
