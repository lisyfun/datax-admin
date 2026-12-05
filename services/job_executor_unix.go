//go:build unix

package services

import (
	"os/exec"
	"syscall"
)

// configureProcessGroup 将子进程放入独立进程组，便于超时或手动取消时连同其所有子进程一并终止。
func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// killProcessGroup 终止整个进程组（负 PID）。
func killProcessGroup(pid int) {
	if pid <= 0 {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
}
