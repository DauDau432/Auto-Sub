//go:build !windows

package main

import (
	"os"
	"os/exec"
)

// newCmd tạo exec.Cmd bình thường trên non-Windows.
func newCmd(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

// bindToApp: chỉ cần trên Windows
func bindToApp(p *os.Process) {}
