//go:build !windows

package service

import (
	"errors"
	"os/exec"
)

func configureProcess(cmd *exec.Cmd) {}

func killProcessTree(pid int) error {
	return errors.New("process-tree kill is only implemented on Windows")
}
