//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/winsec"
)

type installOptions struct {
	EnableProvision bool
	DevnetHome      string
	RPCPort         int
	P2PPort         int
	ABCIPort        int
}

func installService(opts installOptions) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot resolve service executable: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return err
	}
	p := resolvedPaths()
	dataDirs := []string{
		p.Base,
		filepath.Join(p.Base, "logs"),
		filepath.Join(p.Base, "nodes"),
		filepath.Join(p.Base, "nodes", "devnet"),
	}
	for _, dir := range dataDirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create data directory %s: %w", dir, err)
		}
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("administrator privileges are required: %w", err)
	}
	defer m.Disconnect()

	if s, err := m.OpenService(serviceName); err == nil {
		_ = s.Close()
		return fmt.Errorf("service %s is already installed", serviceName)
	}

	cfg := mgr.Config{
		DisplayName:      displayName,
		Description:      description,
		StartType:        windows.SERVICE_DEMAND_START,
		ErrorControl:     mgr.ErrorNormal,
		ServiceStartName: `NT SERVICE\` + serviceName,
		SidType:          windows.SERVICE_SID_TYPE_UNRESTRICTED,
	}
	s, err := m.CreateService(serviceName, exe, cfg, "--service")
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}
	defer s.Close()

	if err := hardenDataDirs(dataDirs); err != nil {
		_ = s.Delete()
		return err
	}
	if err := writeInitialSettings(p, opts); err != nil {
		_ = s.Delete()
		return err
	}

	fmt.Printf("Installed service %s.\n", serviceName)
	fmt.Printf("  executable : %s\n", exe)
	fmt.Printf("  account    : NT SERVICE\\%s\n", serviceName)
	fmt.Printf("  account SID: %s\n", winsec.VirtualServiceSID(serviceName))
	fmt.Printf("  data root  : %s\n", p.Base)
	fmt.Printf("  start type : Manual (auto-start requires explicit consent and administrator action)\n")
	fmt.Printf("  devnet home: %s\n", filepath.Join(p.Base, "nodes", "devnet"))
	if opts.EnableProvision {
		fmt.Printf("  devnet init: enabled in the dashboard (local disposable chain only)\n")
	} else {
		fmt.Printf("  devnet init: disabled (initialize the data folder with the advanced CLI)\n")
	}
	if !strings.HasPrefix(strings.ToLower(exe), strings.ToLower(os.Getenv("ProgramFiles"))) {
		fmt.Printf("WARNING: the service executable is outside Program Files. Install from an administrator-only directory so a standard user cannot replace it.\n")
	}
	fmt.Printf("Next: start the service, then open the dashboard.\n")
	return nil
}

func hardenDataDirs(dirs []string) error {
	for _, dir := range dirs {
		args := append([]string{dir}, winsec.ServiceDataACL(serviceName)...)
		icacls := filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe")
		if _, statErr := os.Stat(icacls); statErr != nil {
			icacls = "icacls"
		}
		out, err := exec.Command(icacls, args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("set ACL on %s with icacls: %w: %s", dir, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// writeInitialSettings records the administrator's install-time choices. The
// service account and Administrators own the file; the dashboard can read the
// settings through the service but can never change binary paths or enable
// provisioning itself.
func writeInitialSettings(p settings.Paths, opts installOptions) error {
	path := filepath.Join(p.Base, "service.json")
	cfg := settings.Defaults(p)
	existing, exists, err := settings.Load(path, cfg)
	if err != nil {
		return fmt.Errorf("existing service settings are invalid: %w", err)
	}
	if exists {
		cfg = existing
	}
	cfg.ProvisionAllowed = opts.EnableProvision
	if opts.DevnetHome != "" {
		cfg.DevnetHome = opts.DevnetHome
	}
	if opts.RPCPort > 0 {
		cfg.DevnetRPCPort = opts.RPCPort
	}
	if opts.P2PPort > 0 {
		cfg.DevnetP2PPort = opts.P2PPort
	}
	if opts.ABCIPort > 0 {
		cfg.DevnetABCIPort = opts.ABCIPort
	}
	if cfg.NodeBinary == "" {
		cfg.NodeBinary = filepath.Join(p.ExeDir, "svc-node.exe")
	}
	if err := cfg.Validate(p); err != nil {
		return fmt.Errorf("cannot write service settings: %w", err)
	}
	if err := settings.Save(path, cfg); err != nil {
		return fmt.Errorf("cannot write service settings: %w", err)
	}
	return hardenFile(path)
}

func hardenFile(path string) error {
	sid := winsec.VirtualServiceSID(serviceName)
	icacls := filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe")
	if _, err := os.Stat(icacls); err != nil {
		icacls = "icacls"
	}
	args := []string{
		path,
		"/inheritance:r",
		"/grant:r", "*S-1-5-18:F",
		"/grant:r", "*S-1-5-32-544:F",
		"/grant:r", "*" + sid + ":F",
	}
	out, err := exec.Command(icacls, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("set ACL on %s with icacls: %w: %s", path, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func uninstallService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("administrator privileges are required: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		fmt.Printf("Service %s is not installed.\n", serviceName)
		return nil
	}
	defer s.Close()

	status, err := s.Query()
	if err == nil && status.State != svc.Stopped {
		_, _ = s.Control(svc.Stop)
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			status, err = s.Query()
			if err == nil && status.State == svc.Stopped {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
	if err := s.Delete(); err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	fmt.Printf("Removed service %s. Data was kept at %s.\n", serviceName, resolvedPaths().Base)
	return nil
}
