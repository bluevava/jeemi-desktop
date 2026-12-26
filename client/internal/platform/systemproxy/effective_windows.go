package systemproxy

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Query the interactive user's current connection, never LocalSystem. The
// WinHTTP API returns allocated strings. Only compare the manual proxy in
// memory, never read the script URL or run PAC/WPAD on behalf of a browser.
func connectionSettings(current snapshot) (matches, script, detect bool, err error) {
	var cfg struct {
		AutoDetect    int32
		AutoConfigURL *uint16
		Proxy         *uint16
		Bypass        *uint16
	}
	get := windows.NewLazySystemDLL("winhttp.dll").NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	if err := get.Find(); err != nil {
		return false, false, false, err
	}
	ok, _, callErr := get.Call(uintptr(unsafe.Pointer(&cfg)))
	if ok == 0 {
		return false, false, false, callErr
	}
	free := windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")
	for _, ptr := range []*uint16{cfg.AutoConfigURL, cfg.Proxy, cfg.Bypass} {
		if ptr != nil {
			defer free.Call(uintptr(unsafe.Pointer(ptr)))
		}
	}
	matches = (cfg.Proxy == nil || *cfg.Proxy == 0) && current.ProxyEnable == 0
	if cfg.Proxy != nil && current.ProxyEnable == 1 {
		matches = windows.UTF16PtrToString(cfg.Proxy) == current.ProxyServer
	}
	return matches, cfg.AutoConfigURL != nil && *cfg.AutoConfigURL != 0, cfg.AutoDetect != 0, nil
}
