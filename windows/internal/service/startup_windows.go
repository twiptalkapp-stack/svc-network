//go:build windows

package service

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const ServiceName = "SvcValidator"

// serviceStartType queries only SERVICE_QUERY_CONFIG, which the least-privilege
// service account is allowed to read. mgr.Connect requests SC_MANAGER_ALL_ACCESS
// and would fail for that account.
func serviceStartType() string {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(scm)

	name, err := windows.UTF16PtrFromString(ServiceName)
	if err != nil {
		return "unknown"
	}
	h, err := windows.OpenService(scm, name, windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(h)

	var needed uint32
	_ = windows.QueryServiceConfig(h, nil, 0, &needed)
	if needed == 0 {
		return "unknown"
	}
	buf := make([]byte, needed)
	cfg := (*windows.QUERY_SERVICE_CONFIG)(unsafe.Pointer(&buf[0]))
	if err := windows.QueryServiceConfig(h, cfg, uint32(len(buf)), &needed); err != nil {
		return "unknown"
	}
	return startTypeName(cfg.StartType)
}
