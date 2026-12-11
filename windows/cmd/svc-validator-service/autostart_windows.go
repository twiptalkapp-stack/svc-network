//go:build windows

package main

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/service"
)

// setAutoStart changes the SCM start type. Enabling auto-start is refused
// unless the dashboard recorded explicit, current consent. Disabling is always
// allowed because turning a feature off must not be blocked.
func setAutoStart(enable bool) error {
	if enable {
		p := resolvedPaths()
		rec, err := (&consent.Store{Path: filepath.Join(p.Base, "auto-start-consent.json")}).Load()
		if err := service.RequireAutoStartConsent(rec, err); err != nil {
			return err
		}
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("administrator privileges are required: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("service %s is not installed: %w", serviceName, err)
	}
	defer s.Close()

	cfg, err := s.Config()
	if err != nil {
		return fmt.Errorf("read service configuration: %w", err)
	}
	if enable {
		cfg.StartType = windows.SERVICE_AUTO_START
	} else {
		cfg.StartType = windows.SERVICE_DEMAND_START
	}
	if err := s.UpdateConfig(cfg); err != nil {
		return fmt.Errorf("update service configuration: %w", err)
	}
	if enable {
		fmt.Println("Auto-start enabled. The service will start when Windows starts; the node still requires the Start button.")
	} else {
		fmt.Println("Auto-start disabled. The service will start only when an administrator or user starts it.")
	}
	return nil
}
