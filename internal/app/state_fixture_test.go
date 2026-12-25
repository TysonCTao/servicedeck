package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"servicedeck/internal/domain"
)

// newFixtureApp returns an App wired against a private copy of the fixture, so
// the load-time migration cannot modify the checked-in file.
func newFixtureApp(t *testing.T) *App {
	t.Helper()

	payload, err := os.ReadFile(filepath.Join("testdata", "state-v0.3.1.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	dataFile := filepath.Join(t.TempDir(), "service-state.json")
	if err := os.WriteFile(dataFile, payload, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	return &App{
		managedServices:        map[string]domain.ManagedService{},
		defaults:               map[string]domain.ManagedServiceDefaults{},
		virtualMachines:        map[string]domain.VirtualMachine{},
		suppressedAutoServices: map[string]struct{}{},
		basicSettings:          domain.DefaultBasicSettings(),
		themeSettings:          domain.DefaultThemeSettings(),
		clock:                  time.Now,
		dataFile:               dataFile,
	}
}

// The fixture is a copy of a real state file. Loading it must preserve every
// user-visible field, because breaking this silently loses a user's services.
func TestStateFixtureLoadsUnchanged(t *testing.T) {
	app := newFixtureApp(t)
	if err := app.loadFromDisk(); err != nil {
		t.Fatalf("loadFromDisk: %v", err)
	}

	if len(app.managedServices) != 3 {
		t.Fatalf("loaded %d services, want 3", len(app.managedServices))
	}
	if len(app.order) != 3 || app.order[0] != "nginx" || app.order[1] != "mysql80" || app.order[2] != "redis-cache" {
		t.Fatalf("service order = %v", app.order)
	}

	nginx := app.managedServices["nginx"]
	if nginx.Name != "Nginx" || nginx.Type != "nginx" || !nginx.Pinned || nginx.Status != "running" {
		t.Fatalf("nginx = %+v", nginx)
	}
	if len(nginx.Ports) != 2 || nginx.Ports[0] != "80" {
		t.Fatalf("nginx ports = %v", nginx.Ports)
	}
	if nginx.StatusCheck == nil || nginx.StatusCheck.Result != domain.CheckResultSuccess {
		t.Fatalf("nginx status check = %+v", nginx.StatusCheck)
	}

	mysql := app.managedServices["mysql80"]
	if mysql.Source != domain.SourceWindowsService || !mysql.IsService || mysql.ServiceName != "MySQL80" {
		t.Fatalf("mysql service identity = %+v", mysql)
	}
	if mysql.NotesKind != domain.NotesKindWindowsService {
		t.Fatalf("mysql notes kind = %q", mysql.NotesKind)
	}
	if mysql.Version != "8.0.36" {
		t.Fatalf("mysql version = %q", mysql.Version)
	}

	redis := app.managedServices["redis-cache"]
	if redis.Source != domain.SourceDockerContainer || redis.SourceRef != "9f3c2b1a" {
		t.Fatalf("redis container identity = %+v", redis)
	}

	if len(app.defaults) != 2 {
		t.Fatalf("loaded %d defaults, want 2", len(app.defaults))
	}
	if !app.defaults["nginx"].Enabled {
		t.Fatal("nginx default lost its enabled flag")
	}
	if app.defaults["mysql"].Enabled {
		t.Fatal("mysql default must stay disabled")
	}

	if app.basicSettings.Language != domain.LanguageZhCN || !app.basicSettings.AutoCheckUpdates || !app.basicSettings.LaunchAtStartup {
		t.Fatalf("basic settings = %+v", app.basicSettings)
	}
	if app.themeSettings.AccentColor != "#526642" || app.themeSettings.Style != domain.ThemeStyleClassic {
		t.Fatalf("theme = %+v", app.themeSettings)
	}
	if len(app.logs) != 2 || app.logs[0].ActionKey != "start" || app.logs[1].Success {
		t.Fatalf("logs = %+v", app.logs)
	}

	if len(app.virtualMachines) != 1 {
		t.Fatalf("loaded %d virtual machines, want 1", len(app.virtualMachines))
	}
	machine := app.virtualMachines["vm-local-ubuntu"]
	if machine.Host != "10.0.0.5" || machine.Protocol != domain.VMProtocolSSH || !machine.HasCredential {
		t.Fatalf("virtual machine = %+v", machine)
	}
	if machine.CredentialCipher == "" {
		t.Fatal("virtual machine credential cipher was dropped")
	}

	if app.compactBounds.Width != 500 || app.compactBounds.Height != 300 {
		t.Fatalf("compact bounds = %+v", app.compactBounds)
	}
	if _, ok := app.suppressedAutoServices[domain.TypeOllama]; !ok {
		t.Fatalf("suppressed auto services = %v", app.suppressedAutoServices)
	}
}

// Saving the loaded state must produce a file the next launch reads back with
// the same content, so upgrading twice is not destructive.
func TestStateFixtureRoundTrips(t *testing.T) {
	app := newFixtureApp(t)
	if err := app.loadFromDisk(); err != nil {
		t.Fatalf("loadFromDisk: %v", err)
	}
	if err := app.saveLocked(); err != nil {
		t.Fatalf("saveLocked: %v", err)
	}

	payload, err := os.ReadFile(app.dataFile)
	if err != nil {
		t.Fatalf("read saved state: %v", err)
	}
	var stored domain.AppState
	if err := json.Unmarshal(payload, &stored); err != nil {
		t.Fatalf("decode saved state: %v", err)
	}

	if len(stored.Items) != 3 || stored.Items[1].ID != "mysql80" || stored.Items[2].SourceRef != "9f3c2b1a" {
		t.Fatalf("saved items = %+v", stored.Items)
	}
	if len(stored.Defaults) != 2 || len(stored.Logs) != 2 || len(stored.VirtualMachines) != 1 {
		t.Fatalf("saved collections = %d defaults, %d logs, %d vms", len(stored.Defaults), len(stored.Logs), len(stored.VirtualMachines))
	}
	if stored.CompactWindowBounds.Width != 500 {
		t.Fatalf("saved compact bounds = %+v", stored.CompactWindowBounds)
	}
	if stored.SchemaVersion != domain.StateSchemaVersion {
		t.Fatalf("saved schema version = %d", stored.SchemaVersion)
	}
}
