//go:build windows

package pipeline

import (
	"os/exec"
	"syscall"
)

// NewCmd tạo exec.Cmd và ẩn cửa sổ console trên Windows.
// Dùng thay thế exec.Command ở mọi nơi gọi subprocess (ffmpeg, whisper, python...).
func NewCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
