//go:build windows

package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

const (
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNewProcessGroup | createNoWindow,
	}
}

// killProcessTree terminates the node and any children it spawned (for example
// the CometBFT process). It invokes taskkill directly, never through a shell.
func killProcessTree(pid int) error {
	if pid <= 0 {
		return nil
	}
	cmd := exec.Command(systemExe("taskkill.exe"), "/T", "/F", "/PID", strconv.Itoa(pid))
	configureProcess(cmd)
	return cmd.Run()
}

func systemExe(name string) string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = os.Getenv("WINDIR")
	}
	if root == "" {
		return name
	}
	return filepath.Join(root, "System32", name)
}
