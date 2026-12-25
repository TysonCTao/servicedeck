//go:build darwin || linux

package platform

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// LoginShellEnv returns the environment entries a command started by a desktop
// launcher is missing. A GUI app inherits the launcher's minimal PATH, which
// does not include Homebrew, nvm or other tools that the user's shell rc files
// add, so those commands would fail only when the app is not started from a
// terminal.
func LoginShellEnv() []string {
	if path := loginShellPATH(); path != "" {
		return []string{"PATH=" + path}
	}
	return nil
}

func loginShellPATH() string {
	shell := strings.TrimSpace(os.Getenv("SHELL"))
	if shell == "" {
		shell = "/bin/zsh"
		if _, err := os.Stat(shell); err != nil {
			shell = "/bin/sh"
		}
	}

	// -i makes the shell read its interactive rc files, which is where Homebrew
	// and version managers put their PATH entries. The timeout keeps a slow or
	// misbehaving rc file from delaying startup.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, shell, "-ilc", `printf '%s' "$PATH"`).Output()
	if err != nil {
		return ""
	}

	value := strings.TrimSpace(string(output))
	// Interactive rc files may print a banner first; the PATH is the last line.
	if index := strings.LastIndexByte(value, '\n'); index >= 0 {
		value = strings.TrimSpace(value[index+1:])
	}
	if value == "" || !strings.Contains(value, "/usr/bin") {
		return ""
	}
	return value
}
