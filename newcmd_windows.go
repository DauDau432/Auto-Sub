//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// newCmd tạo exec.Cmd và ẩn cửa sổ console trên Windows.
func newCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
