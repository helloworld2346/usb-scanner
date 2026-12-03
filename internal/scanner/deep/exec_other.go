//go:build !windows

package deep

import "os/exec"

func hideConsole(*exec.Cmd) {} // unix không có console window
