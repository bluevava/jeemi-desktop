package runtime

import (
	"context"
	"errors"
	"time"

	"jeemi/internal/platform/requirements"
	"jeemi/internal/platform/systemproxy"
	"jeemi/internal/runtimeconfig"
)

// Only the real Windows service controller implements these local checks.
// Tests provide a fake, so a simulated Windows session cannot touch the host.
type windowsNetwork interface {
	TUNReadiness(context.Context, runtimeconfig.Preferences) systemproxy.NetworkReport
	CheckNetwork(context.Context, runtimeconfig.Preferences, systemproxy.NetworkReport, bool, bool) systemproxy.NetworkReport
}

func (m *Manager) windowsNetwork() windowsNetwork {
	if m.goos != "windows" {
		return nil
	}
	w, _ := m.systemProxy.(windowsNetwork)
	return w
}

func readTUN(ctx context.Context, w windowsNetwork, p runtimeconfig.Preferences) systemproxy.NetworkReport {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	return w.TUNReadiness(ctx, p)
}

// Retry only an incomplete Jeemi adapter or absent auto-routes. Reusing the
// verified candidate keeps the existing start/reload rollback boundaries.
func (m *Manager) prepareWindowsTUN(ctx context.Context, w windowsNetwork, client *controllerClient, g Generation) (systemproxy.NetworkReport, error) {
	r := readTUN(ctx, w, g.Preferences)
	if !r.NeedsTUNRetry() || ctx.Err() != nil {
		return r, ctx.Err()
	}
	retry, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := client.SetTUN(retry, false); err != nil {
		return r, err
	}
	if err := m.reloadConfiguration(retry, client, g.ConfigPath); err != nil {
		return r, err
	}
	if err := client.WaitHealthy(retry); err != nil {
		return r, err
	}
	r = readTUN(retry, w, g.Preferences)
	r.Retried = true
	if r.NeedsTUNRetry() {
		return r, &requirements.Error{Code: "windows_tun_not_ready", Message: "Windows TUN adapter, address or automatic route is unavailable"}
	}
	return r, retry.Err()
}

// CheckWindowsNetwork uses the actual generation, never a draft or a
// caller-supplied endpoint. Do not queue a repair behind a stop or reload.
func (m *Manager) CheckWindowsNetwork(ctx context.Context, id string, repair bool) error {
	w := m.windowsNetwork()
	if w == nil || !m.operationMu.TryLock() {
		return errors.New("network check unavailable")
	}
	defer m.operationMu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	m.networkCancel = cancel
	active, process := m.active, m.process
	status := cloneStatus(m.status)
	m.mu.Unlock()
	defer func() {
		cancel()
		m.mu.Lock()
		m.networkCancel = nil
		m.mu.Unlock()
	}()
	if active == nil || process == nil || id == "" || active.ID != id || status.State != StateRunning || !status.ControllerReady || processExited(process) || ctx.Err() != nil {
		return errors.New("network session changed")
	}
	var report systemproxy.NetworkReport
	if active.Preferences.ProxyMode == runtimeconfig.ProxyModeTUN {
		report = readTUN(ctx, w, active.Preferences)
	}
	report = w.CheckNetwork(ctx, active.Preferences, report, true, repair)
	if old := status.Network; old != nil {
		report.Retried = old.Retried
		if old.Proxy == "redirected" && report.Proxy == "local" {
			report.Proxy = "redirected"
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if processExited(process) {
		return errors.New("network session ended")
	}
	m.mu.Lock()
	m.status.Network = &report
	m.mu.Unlock()
	return nil
}

func (m *Manager) cancelNetworkCheck() {
	m.mu.RLock()
	cancel := m.networkCancel
	m.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}
