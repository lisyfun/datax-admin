//go:build windows

package services

import (
	"os"
	"os/exec"
)

// configureProcessGroup Windows 平台的进程组配置占位实现。
func configureProcessGroup(cmd *exec.Cmd) {}

// killProcessGroup 在 Windows 平台尝试终止指定进程。
func killProcessGroup(pid int) {
	if pid <= 0 {
		return
	}
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
}
