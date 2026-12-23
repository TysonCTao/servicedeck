package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"servicedeck/internal/domain"
)

func TestFreshStateStartsWithNoServices(t *testing.T) {
	dataFile := filepath.Join(t.TempDir(), "service-state.json")
	a := &App{
		dataFile:        dataFile,
		clock:           time.Now,
		managedServices: make(map[string]domain.ManagedService),
		defaults:        make(map[string]domain.ManagedServiceDefaults),
		basicSettings:   domain.DefaultBasicSettings(),
		themeSettings:   domain.DefaultThemeSettings(),
	}

	a.loadSeeds(domain.SeedManagedServices(), domain.SeedDefaults())

	if len(a.managedServices) != 0 {
		t.Fatalf("fresh state has %d services, want 0", len(a.managedServices))
	}
	if len(a.order) != 0 {
		t.Fatalf("fresh state order has %d entries, want 0", len(a.order))
	}

	payload, err := os.ReadFile(dataFile)
	if err != nil {
		t.Fatalf("read fresh state: %v", err)
	}
	var state domain.AppState
	if err := json.Unmarshal(payload, &state); err != nil {
		t.Fatalf("decode fresh state: %v", err)
	}
	if len(state.Items) != 0 {
		t.Fatalf("persisted fresh state has %d services, want 0", len(state.Items))
	}
	if len(state.Defaults) != len(domain.SeedDefaults()) {
		t.Fatalf("persisted fresh state has %d defaults, want %d", len(state.Defaults), len(domain.SeedDefaults()))
	}
}
