package systemproxy

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"

	"jeemi/internal/runtimeconfig"
)

// Keep the Windows journal in the helper's account directory. Only the three
// manual WinINET values are managed. PAC scripts and credentials are never read
// into the journal or returned by a diagnostic.
type guardedBackend interface {
	backend
	writeIfCurrent(context.Context, snapshot, snapshot) error
	automaticAllowed() bool
}

const defaultProxyBypass = "localhost;127.*;192.168.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;<local>"

var errSettingsChanged = errors.New("Windows proxy settings changed during network recovery")

func validRecovery(s recoveryState) bool {
	if s.Version == 1 || s.Version == 2 {
		return s.Applied == nil && !s.TUN
	}
	return s.Version == 3 && s.Applied != nil && s.Snapshot.Backend == "windows" &&
		s.Applied.Backend == "windows" && s.Applied.ProxyServerExists && s.Applied.ProxyEnable == 1 &&
		s.Applied.ProxyEnableExists && s.Snapshot.ProxyOverrideCaptured && s.Applied.ProxyOverrideCaptured
}

func sameServer(a, b snapshot) bool {
	return a.ProxyServerExists == b.ProxyServerExists && a.ProxyServer == b.ProxyServer
}
func sameEnable(a, b snapshot) bool {
	return a.ProxyEnableExists == b.ProxyEnableExists && a.ProxyEnable == b.ProxyEnable
}
func sameOverride(a, b snapshot) bool {
	return a.ProxyOverrideExists == b.ProxyOverrideExists && a.ProxyOverride == b.ProxyOverride
}
func sameManual(a, b snapshot) bool {
	return sameServer(a, b) && sameEnable(a, b) && sameOverride(a, b)
}

func (m *manager) applyManual(ctx context.Context, b guardedBackend, server string) error {
	state, exists, err := m.loadState()
	if err != nil {
		return err
	}
	if exists {
		if err := m.restoreState(ctx, state); err != nil {
			return err
		}
	}
	before, err := b.Capture(ctx)
	if err != nil {
		return err
	}
	after := before
	after.ProxyEnableExists, after.ProxyEnable = true, 1
	after.ProxyServerExists, after.ProxyServer = true, server
	after.ProxyOverrideExists, after.ProxyOverride = true, defaultProxyBypass
	return m.commitGuarded(ctx, b, before, after, false)
}

func (m *manager) commitGuarded(ctx context.Context, b guardedBackend, before, after snapshot, tun bool) error {
	s := recoveryState{Version: 3, Snapshot: before, Applied: &after, TUN: tun}
	if err := m.saveState(s); err != nil {
		return err
	}
	if err := b.writeIfCurrent(ctx, before, after); err != nil {
		if errors.Is(err, errSettingsChanged) {
			// No writes were made. A concurrent user edit owns the new values.
			return errors.Join(err, m.discardJournal())
		}
		return errors.Join(err, m.rollback(s))
	}
	if err := b.Notify(ctx); err != nil {
		return errors.Join(err, m.rollback(s))
	}
	return nil
}

func (m *manager) restoreGuarded(ctx context.Context, s recoveryState) error {
	b, ok := m.backend.(guardedBackend)
	if !ok {
		return errors.New("Windows proxy recovery backend unavailable")
	}
	current, err := b.Capture(ctx)
	if err != nil {
		return err
	}
	original, applied := s.Snapshot, *s.Applied
	desired := current
	// A new endpoint also owns its enable flag. Preserve a later explicit
	// disable, and never re-enable a proxy changed by another program.
	if sameServer(current, applied) {
		desired.ProxyServerExists, desired.ProxyServer = original.ProxyServerExists, original.ProxyServer
		if !s.TUN && sameEnable(current, applied) {
			desired.ProxyEnableExists, desired.ProxyEnable = original.ProxyEnableExists, original.ProxyEnable
		}
	}
	if !s.TUN && sameOverride(current, applied) {
		desired.ProxyOverrideExists, desired.ProxyOverride = original.ProxyOverrideExists, original.ProxyOverride
	}
	if sameManual(current, desired) {
		return nil
	}
	return b.writeIfCurrent(ctx, current, desired)
}

// Accept an unambiguous numeric loopback proxy only. Never resolve host names
// or rewrite remote, mixed-destination, credential-bearing or unknown schemes.
func loopbackProxy(value string) (uint16, bool) {
	var port uint16
	seen := map[string]bool{}
	items := strings.Split(value, ";")
	if len(items) > 3 {
		return 0, false
	}
	for _, item := range items {
		kind, address, has := strings.Cut(strings.TrimSpace(item), "=")
		if !has && len(items) == 1 {
			kind, address = "http", kind
		}
		if seen[kind] || (kind != "http" && kind != "https" && kind != "socks") {
			return 0, false
		}
		seen[kind] = true
		host, raw, err := net.SplitHostPort(address)
		n, e := strconv.ParseUint(raw, 10, 16)
		if err != nil || host != "127.0.0.1" || e != nil || n == 0 || strconv.FormatUint(n, 10) != raw || (port != 0 && port != uint16(n)) {
			return 0, false
		}
		port = uint16(n)
	}
	return port, true
}

// GuardTUN is invoked by the authenticated Windows service only after the GUI
// confirmed a working automatic TUN route and repeated local listener absence.
// Recheck listener absence in the helper, without making privileged connections.
func (m *manager) GuardTUN(ctx context.Context, p runtimeconfig.Preferences, unused func(uint16) bool) (bool, error) {
	b, ok := m.backend.(guardedBackend)
	if !ok || p.ProxyMode != runtimeconfig.ProxyModeTUN || !p.TUNAutoRoute || p.ListenerType != runtimeconfig.ListenerTypeMixed {
		return false, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	state, exists, err := m.loadState()
	if err != nil {
		return false, err
	}
	before, err := b.Capture(ctx)
	if err != nil {
		return false, err
	}
	if exists {
		return state.TUN && state.Applied != nil && sameManual(before, *state.Applied), nil
	}
	port, ok := loopbackProxy(before.ProxyServer)
	if !ok || !before.ProxyServerExists || !before.ProxyEnableExists || before.ProxyEnable != 1 || int(port) == p.ListenPort || !b.automaticAllowed() || !unused(port) {
		return false, nil
	}
	after := before
	after.ProxyServer = strings.ReplaceAll(before.ProxyServer, "127.0.0.1:"+strconv.Itoa(int(port)), "127.0.0.1:"+strconv.Itoa(p.ListenPort))
	if err := m.commitGuarded(ctx, b, before, after, true); err != nil {
		return false, err
	}
	return true, nil
}
