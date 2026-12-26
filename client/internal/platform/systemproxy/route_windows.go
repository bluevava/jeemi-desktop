package systemproxy

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"jeemi/internal/runtimeconfig"
)

func tunDialer(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host != checkHost || port != "443" {
		return nil, errors.New("unexpected network test destination")
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if err != nil {
		return nil, err
	}
	device, err := net.InterfaceByName(runtimeconfig.TUNDeviceName)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsGlobalUnicast() || ip.IsPrivate() {
			continue
		}
		if index, err := bestInterface(ip); err == nil && int(index) == device.Index {
			return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		}
	}
	return nil, errors.New("test route is not on the TUN interface")
}

// The route lookup is local. Never add routes or change metrics. An intentional
// exclusion or another VPN winning the lookup is not a reason to reset either.
func tunReadiness(p runtimeconfig.Preferences) (string, string) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "unknown", ""
	}
	var device *net.Interface
	for i := range interfaces {
		if interfaces[i].Name == runtimeconfig.TUNDeviceName {
			device = &interfaces[i]
			break
		}
	}
	if device == nil {
		return "absent", ""
	}
	if device.Flags&net.FlagUp == 0 || device.Flags&net.FlagRunning == 0 {
		return "down", ""
	}
	addrs, err := device.Addrs()
	if err != nil {
		return "unknown", ""
	}
	usable := false
	for _, a := range addrs {
		if ip, _, err := net.ParseCIDR(a.String()); err == nil && ip.IsGlobalUnicast() && ip.To4() != nil {
			usable = true
			break
		}
	}
	if !usable {
		return "noAddress", ""
	}
	if !p.TUNAutoRoute {
		return "ready", "manual"
	}
	var table *windows.MibIpForwardTable2
	if windows.GetIpForwardTable2(windows.AF_INET, &table) != nil || table == nil {
		return "ready", "unknown"
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	// Don't count the adapter's own connected subnet or host routes as
	// automatic Internet routes.
	found := false
	for _, row := range table.Rows() {
		if int(row.InterfaceIndex) == device.Index && row.Loopback == 0 && row.ValidLifetime != 0 &&
			(row.DestinationPrefix.PrefixLength <= 1 || row.NextHop.Data[0] != 0) {
			found = true
			break
		}
	}
	if !found {
		return "ready", "missing"
	}
	tested := false
	for _, ip := range []netip.Addr{netip.AddrFrom4([4]byte{1, 1, 1, 1}), netip.AddrFrom4([4]byte{208, 67, 222, 222})} {
		if excludedProbe(p, ip) {
			continue
		}
		tested = true
		index, err := bestInterface(ip)
		if err != nil {
			return "ready", "unknown"
		}
		if int(index) != device.Index {
			return "ready", "different"
		}
	}
	if !tested {
		return "ready", "unknown"
	}
	return "ready", "ready"
}

func excludedProbe(p runtimeconfig.Preferences, ip netip.Addr) bool {
	if p.TUNRouteExcludeAddressEnabled {
		for _, value := range p.TUNRouteExcludeAddress {
			if prefix, err := netip.ParsePrefix(value); err == nil && prefix.Contains(ip) {
				return true
			}
		}
	}
	return false
}

func bestInterface(ip netip.Addr) (uint32, error) {
	var index uint32
	var err error
	if ip.Is4() {
		err = windows.GetBestInterfaceEx(&windows.SockaddrInet4{Addr: ip.As4()}, &index)
	} else {
		err = windows.GetBestInterfaceEx(&windows.SockaddrInet6{Addr: ip.As16()}, &index)
	}
	return index, err
}

func (*serviceController) TUNReadiness(ctx context.Context, p runtimeconfig.Preferences) NetworkReport {
	for {
		adapter, route := tunReadiness(p)
		r := NetworkReport{Adapter: adapter, Route: route}
		if adapter == "ready" && (route == "ready" || route == "manual") {
			return r
		}
		select {
		case <-ctx.Done():
			return r
		case <-time.After(140 * time.Millisecond):
		}
	}
}
