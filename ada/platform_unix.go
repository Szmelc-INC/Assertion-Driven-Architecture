//go:build unix

package ada

import (
	"os/exec"
	"syscall"
)

// access reports whether the current user may read, write or execute path
// (mode is R_OK, W_OK or X_OK).
func access(path string, mode uint32) bool { return syscall.Access(path, mode) == nil }

// killTree runs the command in its own process group so a timeout can reap the
// WHOLE tree, including anything it backgrounded (e.g. a stray `sleep 600 &`).
func killTree(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // negative PID == process group
		}
		return nil
	}
}
