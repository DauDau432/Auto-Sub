//go:build !windows

package pipeline

import "os/exec"

// NewCmd tạo exec.Cmd bình thường trên non-Windows (không cần ẩn cửa sổ).
func NewCmd(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}
