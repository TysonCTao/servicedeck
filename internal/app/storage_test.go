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

func TestLoadMigratesLegacyDisplayText(t *testing.T) {
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "service-state.json")
	legacy := domain.AppState{
		Items: []domain.ManagedService{
			{ID: "ollama", Type: "ollama", Name: "Ollama", Notes: "已安装模型（1）：qwen3:8b"},
			{ID: "mysql", Type: "mysql", Name: "MySQL", IsService: true, Notes: "来自 Windows 服务：MySQL91"},
		},
		Logs: []domain.ExecutionLog{
			{Time: "2026-12-25 10:00:00", ServiceID: "servers", Action: "启动远程服务 · nginx"},
			{Time: "2026-12-25 10:01:00", ServiceID: "servers", Action: "已停止"},
		},
	}
	payload, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatalf("encode legacy state: %v", err)
	}
	if err := os.WriteFile(dataFile, payload, 0o644); err != nil {
		t.Fatalf("write legacy state: %v", err)
	}

	a := &App{
		dataFile:        dataFile,
		clock:           time.Now,
		managedServices: make(map[string]domain.ManagedService),
		defaults:        make(map[string]domain.ManagedServiceDefaults),
		basicSettings:   domain.DefaultBasicSettings(),
		themeSettings:   domain.DefaultThemeSettings(),
	}
	if err := a.loadFromDisk(); err != nil {
		t.Fatalf("load legacy state: %v", err)
	}

	ollama := a.managedServices["ollama"]
	if ollama.NotesKind != domain.NotesKindOllamaModels {
		t.Fatalf("ollama NotesKind = %q, want %q", ollama.NotesKind, domain.NotesKindOllamaModels)
	}
	if ollama.Notes != "已安装模型（1）：qwen3:8b" {
		t.Fatalf("ollama notes text changed: %q", ollama.Notes)
	}
	mysql := a.managedServices["mysql"]
	if mysql.NotesKind != domain.NotesKindWindowsService {
		t.Fatalf("windows service NotesKind = %q, want %q", mysql.NotesKind, domain.NotesKindWindowsService)
	}
	if len(mysql.NotesArgs) != 1 || mysql.NotesArgs[0] != "MySQL" {
		t.Fatalf("windows service NotesArgs = %v, want [MySQL]", mysql.NotesArgs)
	}

	if len(a.logs) != 2 {
		t.Fatalf("loaded %d logs, want 2", len(a.logs))
	}
	if got := a.logs[0].ActionKey; got != string(domain.LogActionServerServiceStart) {
		t.Fatalf("first log ActionKey = %q, want %q", got, domain.LogActionServerServiceStart)
	}
	if got := a.logs[0].ActionArgs["name"]; got != "nginx" {
		t.Fatalf("first log ActionArgs[name] = %q, want nginx", got)
	}
	if a.logs[0].Action != "启动远程服务 · nginx" {
		t.Fatalf("first log Action changed: %q", a.logs[0].Action)
	}
	if a.logs[1].ActionKey != "" {
		t.Fatalf("unrecognized action gained a key: %q", a.logs[1].ActionKey)
	}

	stored, err := os.ReadFile(dataFile)
	if err != nil {
		t.Fatalf("read migrated state: %v", err)
	}
	var migrated domain.AppState
	if err := json.Unmarshal(stored, &migrated); err != nil {
		t.Fatalf("decode migrated state: %v", err)
	}
	if migrated.SchemaVersion != domain.StateSchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", migrated.SchemaVersion, domain.StateSchemaVersion)
	}
}
