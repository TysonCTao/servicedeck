package integration

import (
	"testing"

	"servicedeck/internal/domain"
)

func TestParseSystemctlUnits(t *testing.T) {
	output := "  nginx.service loaded active running A high performance web server\n" +
		"● broken.service loaded failed failed Broken unit\n" +
		"  timer.timer loaded active waiting A timer\n" +
		"UNIT LOAD ACTIVE SUB DESCRIPTION\n"
	units := parseSystemctlUnits(output)
	if len(units) != 2 {
		t.Fatalf("parsed %d units, want 2: %+v", len(units), units)
	}
	if units[0].Unit != "nginx.service" || units[0].ActiveState != "active" || units[0].Description != "A high performance web server" {
		t.Fatalf("first unit = %+v", units[0])
	}
	if units[1].Unit != "broken.service" || units[1].ActiveState != "failed" {
		t.Fatalf("failed unit = %+v", units[1])
	}
}

func TestNormalizeSystemdServiceState(t *testing.T) {
	cases := map[string]string{
		"active":       "running",
		"activating":   "starting",
		"deactivating": "starting",
		"inactive":     "stopped",
		"failed":       "stopped",
	}
	for state, want := range cases {
		if got := NormalizeSystemdServiceState(state, ""); got != want {
			t.Fatalf("NormalizeSystemdServiceState(%q) = %q, want %q", state, got, want)
		}
	}
}

func TestBuildSystemdCandidate(t *testing.T) {
	candidate := buildSystemdCandidate(systemdUnit{
		Unit:        "redis-server.service",
		ActiveState: "active",
		SubState:    "running",
		Description: "Advanced key-value store",
	}, "system")
	if candidate.Name != "redis-server.service" || candidate.Source != domain.SourceSystemdService {
		t.Fatalf("candidate identity = %+v", candidate)
	}
	if candidate.Scope != "system" || candidate.Type != "redis" {
		t.Fatalf("candidate scope/type = %+v", candidate)
	}
}
