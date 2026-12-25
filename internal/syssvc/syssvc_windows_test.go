//go:build windows

package syssvc

import (
	"strings"
	"testing"
	"time"

	"servicedeck/internal/domain"
)

type recordingRunner struct {
	command string
	workdir string
	output  string
	err     error
	calls   int
}

func (r *recordingRunner) Run(_ domain.ManagedService, command string, workdir string, _ time.Duration) (string, error) {
	r.calls++
	r.command = command
	r.workdir = workdir
	return r.output, r.err
}

func (r *recordingRunner) RunSilent(to domain.ManagedService, command string, workdir string, timeout time.Duration) (string, error) {
	return r.Run(to, command, workdir, timeout)
}

func windowsServiceItem() domain.ManagedService {
	return domain.ManagedService{
		ID:          "mysql80",
		Name:        "MySQL80",
		Type:        "mysql",
		IsService:   true,
		ServiceName: "MySQL80",
	}
}

// The service manager must keep producing exactly the commands earlier builds
// sent to PowerShell; the settings UI and the execution log show them verbatim.
func TestStatusCommandMatchesPreviousBuild(t *testing.T) {
	runner := &recordingRunner{output: "Running"}
	status, err := Current().Status(runner, windowsServiceItem(), false, 10*time.Second)
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status != "running" {
		t.Fatalf("Status() = %q, want running", status)
	}
	want := `powershell -NoProfile -Command "$svc = Get-Service -Name 'MySQL80' -ErrorAction Stop; $svc.Status"`
	if runner.command != want {
		t.Fatalf("status command = %q, want %q", runner.command, want)
	}
	if runner.workdir != "" {
		t.Fatalf("status workdir = %q, want empty", runner.workdir)
	}
}

func TestStatusMapsWindowsStates(t *testing.T) {
	cases := map[string]string{
		"Running":      "running",
		"StartPending": "starting",
		"StopPending":  "starting",
		"Stopped":      "stopped",
		"Paused":       "stopped",
	}
	for output, want := range cases {
		runner := &recordingRunner{output: output}
		got, err := Current().Status(runner, windowsServiceItem(), true, 10*time.Second)
		if err != nil {
			t.Fatalf("Status(%q) error = %v", output, err)
		}
		if got != want {
			t.Fatalf("Status(%q) = %q, want %q", output, got, want)
		}
	}
}

func TestServiceCommandsMatchPreviousBuild(t *testing.T) {
	previousIsElevated := isElevated
	t.Cleanup(func() { isElevated = previousIsElevated })
	isElevated = func() bool { return false }

	manager := Current()
	startCommand, startDir := manager.StartSpec(windowsServiceItem())
	stopCommand, stopDir := manager.StopSpec(windowsServiceItem())

	wantStart := `powershell -NoProfile -Command "Start-Service -Name 'MySQL80' -ErrorAction Stop"`
	wantStop := `powershell -NoProfile -Command "Stop-Service -Name 'MySQL80' -ErrorAction Stop"`
	if startCommand != wantStart {
		t.Fatalf("start command = %q, want %q", startCommand, wantStart)
	}
	if stopCommand != wantStop {
		t.Fatalf("stop command = %q, want %q", stopCommand, wantStop)
	}
	if startDir != "" || stopDir != "" {
		t.Fatalf("service workdirs = %q/%q, want empty", startDir, stopDir)
	}
}

func TestServiceCommandsElevateWhenNeeded(t *testing.T) {
	previousIsElevated := isElevated
	t.Cleanup(func() { isElevated = previousIsElevated })
	isElevated = func() bool { return true }

	command, _ := Current().StartSpec(windowsServiceItem())
	if !strings.HasPrefix(command, "powershell -NoProfile -ExecutionPolicy Bypass -EncodedCommand ") {
		t.Fatalf("elevated start command = %q, want an encoded elevated PowerShell command", command)
	}
}
