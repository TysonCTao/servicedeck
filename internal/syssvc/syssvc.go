// Package syssvc isolates how ServiceDeck starts, stops and probes the native
// service manager. Windows talks to the Service Control Manager; other
// platforms report that native control is unavailable until their manager is
// implemented, so callers never branch on the operating system themselves.
package syssvc

import (
	"strings"
	"time"

	"servicedeck/internal/domain"
)

// shellSingleQuote wraps a value for safe use inside a POSIX shell command.
func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// Kind identifies the native service manager a build talks to.
type Kind string

const (
	// KindNone means the build has no native service manager support.
	KindNone Kind = ""
	// KindWindowsService means services are controlled through the Service
	// Control Manager.
	KindWindowsService Kind = "windows-service"
	// KindLaunchd means services are controlled through launchd.
	KindLaunchd Kind = "launchd"
	// KindSystemd means services are controlled through systemd.
	KindSystemd Kind = "systemd"
)

// Runner is the subset of command.Runner that status probing needs. It is
// declared here so this package does not import internal/command, which itself
// depends on this package.
type Runner interface {
	Run(item domain.ManagedService, command string, workdir string, timeout time.Duration) (string, error)
	RunSilent(item domain.ManagedService, command string, workdir string, timeout time.Duration) (string, error)
}

// Manager is the platform service manager.
type Manager interface {
	// Kind reports which manager this build uses.
	Kind() Kind
	// Handles reports whether life cycle operations for item must go through the
	// native manager instead of the service's configured commands.
	Handles(item domain.ManagedService) bool
	// Status probes the current state and returns "running", "starting" or
	// "stopped".
	Status(r Runner, item domain.ManagedService, writeLog bool, timeout time.Duration) (string, error)
	// StartSpec returns the command and working directory that start item.
	StartSpec(item domain.ManagedService) (command string, workdir string)
	// StopSpec returns the command and working directory that stop item.
	StopSpec(item domain.ManagedService) (command string, workdir string)
}
