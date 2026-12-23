package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"servicedeck/internal/domain"
)

func newEnvironmentTestApp(t *testing.T) *App {
	t.Helper()
	return &App{
		dataFile:        filepath.Join(t.TempDir(), "service-state.json"),
		clock:           time.Now,
		managedServices: make(map[string]domain.ManagedService),
		defaults:        make(map[string]domain.ManagedServiceDefaults),
		basicSettings:   domain.DefaultBasicSettings(),
		themeSettings:   domain.DefaultThemeSettings(),
	}
}

func TestManualEnvironmentCRUD(t *testing.T) {
	app := newEnvironmentTestApp(t)
	executable := filepath.Join(t.TempDir(), "git.exe")
	if err := os.WriteFile(executable, []byte("test"), 0o644); err != nil {
		t.Fatalf("write executable fixture: %v", err)
	}

	state, err := app.CreateEnvironment(domain.EnvironmentInput{
		Name:       "Git Custom",
		Type:       "git",
		Version:    "2.47.0",
		Executable: executable,
		Notes:      "manual test",
	})
	if err != nil {
		t.Fatalf("CreateEnvironment() error = %v", err)
	}
	if len(state.Items) != 1 {
		t.Fatalf("environment count = %d, want 1", len(state.Items))
	}
	created := state.Items[0]
	if created.Source != domain.EnvironmentSourceManual || !created.Available || created.Version != "2.47.0" {
		t.Fatalf("unexpected created environment: %+v", created)
	}
	if created.InstallPath != filepath.Dir(executable) {
		t.Fatalf("install path = %q, want %q", created.InstallPath, filepath.Dir(executable))
	}

	if _, err := app.CreateEnvironment(domain.EnvironmentInput{
		Name:       "Git Duplicate",
		Type:       "git",
		Version:    "2.47.0",
		Executable: executable,
	}); err == nil {
		t.Fatal("duplicate manual environment was accepted")
	}

	updated, err := app.UpdateEnvironment(domain.EnvironmentInput{
		ID:         created.ID,
		Name:       "Git Custom Renamed",
		Type:       "git",
		Version:    "2.47.0",
		Executable: executable,
		Notes:      "updated note",
	})
	if err != nil {
		t.Fatalf("UpdateEnvironment() error = %v", err)
	}
	if len(updated.Items) != 1 || updated.Items[0].Name != "Git Custom Renamed" || updated.Items[0].Source != domain.EnvironmentSourceManual {
		t.Fatalf("unexpected updated environment: %+v", updated.Items)
	}
	if updated.Items[0].ID != created.ID {
		t.Fatalf("environment id changed: %q -> %q", created.ID, updated.Items[0].ID)
	}

	deleted, err := app.DeleteEnvironment(created.ID)
	if err != nil {
		t.Fatalf("DeleteEnvironment() error = %v", err)
	}
	if len(deleted.Items) != 0 {
		t.Fatalf("environment count after delete = %d, want 0", len(deleted.Items))
	}
}
