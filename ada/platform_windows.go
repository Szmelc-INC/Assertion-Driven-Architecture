package ada

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// access reports whether the current user may read, write or execute path
// (mode is R_OK, W_OK or X_OK). Windows has no access(2): reading is tried,
// writing follows the read-only attribute, executing the PATHEXT extensions.
func access(path string, mode uint32) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	switch mode {
	case accessR:
		f, err := os.Open(path)
		if err != nil {
			return false
		}
		f.Close()
		return true
	case accessW:
		return info.Mode().Perm()&0o200 != 0
	case accessX:
		if info.IsDir() {
			return true
		}
		exts := os.Getenv("PATHEXT")
		if exts == "" {
			exts = ".COM;.EXE;.BAT;.CMD"
		}
		ext := filepath.Ext(path)
		for _, e := range strings.Split(exts, ";") {
			if e != "" && strings.EqualFold(e, ext) {
				return true
			}
		}
	}
	return false
}

// killTree makes a timeout end the command's children too: Windows has no
// process groups to signal, taskkill /T walks the tree instead.
func killTree(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() != nil {
			_ = cmd.Process.Kill()
		}
		return nil
	}
}
