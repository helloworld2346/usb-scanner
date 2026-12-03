//go:build windows

package deep

import (
	"os/exec"
	"syscall"
)

// hideConsole ẩn console window khi spawn exe con — tránh cmd nhấp nháy.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
