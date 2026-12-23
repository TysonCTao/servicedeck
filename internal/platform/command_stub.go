//go:build !windows

package platform

import "os/exec"

func ApplyHiddenCommandAttrs(cmd *exec.Cmd) {
	_ = cmd
}
