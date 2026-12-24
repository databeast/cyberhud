//go:build !windows

package source

import (
	"os/exec"
	"syscall"
)

// isolate puts the process in its own process group and makes cancellation kill
// the whole group, so children the command spawned do not outlive the mode.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
