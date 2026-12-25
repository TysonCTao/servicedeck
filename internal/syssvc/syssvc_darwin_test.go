//go:build darwin

package syssvc

import (
	"strings"
	"testing"

	"servicedeck/internal/domain"
)

func launchdServiceItem() domain.ManagedService {
	return domain.ManagedService{
		ID:          "redis",
		Name:        "redis",
		Type:        "redis",
		Source:      domain.SourceLaunchdService,
		SourceRef:   "/Users/me/Library/LaunchAgents/com.example.redis.plist",
		IsService:   true,
		ServiceName: "com.example.redis",
	}
}

// A plain service-mode item is not a launchd job: it keeps its own commands.
func TestHandlesOnlyLaunchdJobs(t *testing.T) {
	if !Current().Handles(launchdServiceItem()) {
		t.Fatal("launchd job was not handled")
	}
	plain := launchdServiceItem()
	plain.Source = ""
	if Current().Handles(plain) {
		t.Fatal("a service without the launchd source must use its own commands")
	}
	noName := launchdServiceItem()
	noName.ServiceName = " "
	if Current().Handles(noName) {
		t.Fatal("a launchd job without a label must not be handled")
	}
}

func TestParseLaunchdStatus(t *testing.T) {
	running, pid := parseLaunchdStatus("gui/501/com.example.redis = {\n\tstate = running\n\tpid = 4321\n}\n")
	if !running || pid != 4321 {
		t.Fatalf("running print = %v/%d", running, pid)
	}
	running, pid = parseLaunchdStatus("gui/501/com.example.idle = {\n\tstate = waiting\n}\n")
	if running || pid != -1 {
		t.Fatalf("waiting print = %v/%d", running, pid)
	}
}

func TestLaunchdCommands(t *testing.T) {
	manager := Current()
	item := launchdServiceItem()

	startCommand, startDir := manager.StartSpec(item)
	if startDir != "" {
		t.Fatalf("start workdir = %q, want empty", startDir)
	}
	if !strings.Contains(startCommand, "launchctl kickstart -k") {
		t.Fatalf("start command = %q", startCommand)
	}
	if !strings.Contains(startCommand, "launchctl bootstrap") {
		t.Fatalf("start command must bootstrap a plist first: %q", startCommand)
	}
	if !strings.Contains(startCommand, "'/Users/me/Library/LaunchAgents/com.example.redis.plist'") {
		t.Fatalf("start command must quote the plist path: %q", startCommand)
	}
	if !strings.Contains(startCommand, "com.example.redis") {
		t.Fatalf("start command = %q", startCommand)
	}

	stopCommand, stopDir := manager.StopSpec(item)
	if stopDir != "" {
		t.Fatalf("stop workdir = %q, want empty", stopDir)
	}
	if !strings.HasPrefix(stopCommand, "/bin/launchctl bootout gui/") {
		t.Fatalf("stop command = %q", stopCommand)
	}

	// Without a plist path the start command can only kickstart.
	noPlist := item
	noPlist.SourceRef = ""
	startOnly, _ := manager.StartSpec(noPlist)
	if strings.Contains(startOnly, "bootstrap") {
		t.Fatalf("start without a plist must not bootstrap: %q", startOnly)
	}
}

func TestShellSingleQuote(t *testing.T) {
	if got := shellSingleQuote("com.example.redis"); got != "'com.example.redis'" {
		t.Fatalf("shellSingleQuote = %q", got)
	}
	if got := shellSingleQuote("it's"); got != `'it'\''s'` {
		t.Fatalf("shellSingleQuote with a quote = %q", got)
	}
}
