package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"servicedeck/internal/domain"
)

const (
	dataDirName   = "servicedeck"
	dataFileName  = "service-state.json"
	exportDirName = "exports"
)

func (a *App) loadSeeds(seedItems []domain.ManagedService, seedDefaults []domain.ManagedServiceDefaults) {
	a.applyDefaults(seedDefaults)
	a.basicSettings = domain.DefaultBasicSettings()
	if err := a.loadFromDisk(); err == nil {
		a.mergeMissingDefaults(seedDefaults)
		return
	}

	for _, item := range seedItems {
		item.LastUpdated = a.nowLabel()
		a.managedServices[item.ID] = item
		a.order = append(a.order, item.ID)
	}
	_ = a.saveLocked()
}

func (a *App) loadFromDisk() error {
	payload, err := a.readStoredState()
	if err != nil {
		return err
	}

	var stored domain.AppState
	if err := json.Unmarshal(payload, &stored); err != nil {
		return err
	}
	if len(stored.Items) == 0 && len(stored.Defaults) == 0 && len(stored.VirtualMachines) == 0 {
		return fmt.Errorf("no persisted state found")
	}

	a.managedServices = make(map[string]domain.ManagedService, len(stored.Items))
	a.order = a.order[:0]
	changed := migrateStoredState(&stored)
	for _, item := range stored.Items {
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" {
			continue
		}
		if item.Type == "" {
			item.Type = domain.NormalizeType(item.Icon)
		}
		if item.Icon == "" {
			item.Icon = item.Type
		}
		item.Source = strings.TrimSpace(item.Source)
		item.SourceRef = strings.TrimSpace(item.SourceRef)
		item.LogPath = strings.TrimSpace(item.LogPath)
		if item.Source == "" && item.IsService &&
			(item.NotesKind == domain.NotesKindWindowsService || strings.HasPrefix(strings.TrimSpace(item.Notes), domain.WindowsServiceNotesPrefix)) {
			item.Source = domain.SourceWindowsService
			changed = true
		}
		normalizedItem := domain.EnforcePlatformDefaults(item)
		if normalizedItem.StartCommand != item.StartCommand || normalizedItem.StatusCommand != item.StatusCommand || normalizedItem.StopCommand != item.StopCommand {
			item = normalizedItem
			changed = true
		}
		if strings.TrimSpace(item.Version) == "" && item.Source == domain.SourceWindowsService {
			if inferred := domain.InferServiceVersionFromMetadata(item.Name, item.Path); inferred != "" {
				item.Version = inferred
				changed = true
			}
		}
		a.managedServices[item.ID] = item
		a.order = append(a.order, item.ID)
	}

	if len(stored.Defaults) > 0 {
		a.defaults = make(map[string]domain.ManagedServiceDefaults, len(stored.Defaults))
		for _, item := range stored.Defaults {
			normalized, err := domain.NormalizeDefaults(item)
			if err != nil {
				continue
			}
			a.defaults[normalized.Type] = normalized
		}
	}

	a.virtualMachines = make(map[string]domain.VirtualMachine, len(stored.VirtualMachines))
	for _, machine := range stored.VirtualMachines {
		machine.ID = strings.TrimSpace(machine.ID)
		if machine.ID == "" {
			continue
		}
		if strings.TrimSpace(machine.Provider) == "" {
			machine.Provider = domain.VMProviderCustom
		}
		machine.Provider = domain.NormalizeVMProvider(machine.Provider)
		machine.GuestOS = domain.NormalizeVMGuestOS(machine.GuestOS)
		machine.Protocol = domain.NormalizeVMProtocol(machine.Protocol)
		machine.AuthMethod = strings.ToLower(strings.TrimSpace(machine.AuthMethod))
		if strings.TrimSpace(machine.Status) == "" {
			machine.Status = domain.VMStatusUnknown
		}
		a.virtualMachines[machine.ID] = machine
	}

	a.basicSettings = domain.NormalizeBasicSettings(stored.BasicSettings)
	a.themeSettings = domain.NormalizeThemeSettings(stored.Theme)
	a.logs = append([]domain.ExecutionLog(nil), stored.Logs...)
	a.environments = append([]domain.EnvironmentEntry(nil), stored.Environments...)
	a.suppressedAutoServices = make(map[string]struct{}, len(stored.SuppressedAutoServices))
	for _, key := range stored.SuppressedAutoServices {
		key = domain.NormalizeType(key)
		if key != "" {
			a.suppressedAutoServices[key] = struct{}{}
		}
	}
	a.environmentLastScannedAt = strings.TrimSpace(stored.EnvironmentLastScannedAt)
	a.mainWindowPlacement = stored.MainWindowPlacement
	if !a.compactBounds.Valid && stored.CompactWindowBounds.Valid {
		a.compactBounds = domain.NormalizeCompactWindowBounds(stored.CompactWindowBounds)
	}

	if changed {
		_ = a.saveLocked()
	}
	return nil
}

// migrateStoredState upgrades state written by older builds. Only fields that
// older builds filled with display text are touched, and the caller writes the
// file back when it reports a change.
func migrateStoredState(stored *domain.AppState) bool {
	if stored == nil {
		return false
	}
	changed := stored.SchemaVersion < domain.StateSchemaVersion

	for index := range stored.Logs {
		entry := &stored.Logs[index]
		if strings.TrimSpace(entry.ActionKey) != "" {
			continue
		}
		key, name, ok := domain.LogActionKeyFromText(entry.Action)
		if !ok {
			continue
		}
		entry.ActionKey = string(key)
		if name != "" {
			entry.ActionArgs = map[string]string{"name": name}
		}
		changed = true
	}

	for index := range stored.Items {
		item := &stored.Items[index]
		if strings.TrimSpace(item.NotesKind) != "" {
			continue
		}
		notes := strings.TrimSpace(item.Notes)
		switch {
		case strings.HasPrefix(notes, domain.OllamaModelsNotesPrefix):
			item.NotesKind = domain.NotesKindOllamaModels
		case strings.HasPrefix(notes, domain.WindowsServiceNotesPrefix):
			item.NotesKind = domain.NotesKindWindowsService
			item.NotesArgs = []string{item.Name}
		default:
			continue
		}
		changed = true
	}

	return changed
}

func (a *App) saveLocked() error {
	state := a.snapshotLocked()
	if err := os.MkdirAll(filepath.Dir(a.dataFile), 0o755); err != nil {
		return err
	}

	payload, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.dataFile, payload, 0o644)
}

func (a *App) storagePath() string {
	return filepath.Join(dataRootDir(), dataFileName)
}

func dataRootDir() string {
	return filepath.Join(executableDir(), dataDirName)
}

func exportsDir() string {
	return filepath.Join(dataRootDir(), exportDirName)
}

func tempDir() string {
	return filepath.Join(dataRootDir(), "temp")
}

// WebviewDataDir returns the WebView2 user data directory.
func WebviewDataDir() string {
	return filepath.Join(dataRootDir(), "webview")
}

func executableDir() string {
	executable, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(executable)
}

func (a *App) readStoredState() ([]byte, error) {
	return os.ReadFile(a.dataFile)
}

var legacyTemplateCategoryIcons = map[string]bool{
	"database":  true,
	"cache":     true,
	"search":    true,
	"queue":     true,
	"registry":  true,
	"web":       true,
	"gateway":   true,
	"appserver": true,
	"storage":   true,
}

func (a *App) mergeMissingDefaults(seeds []domain.ManagedServiceDefaults) {
	changed := false
	for _, item := range seeds {
		existing, ok := a.defaults[item.Type]
		if !ok {
			a.defaults[item.Type] = item
			changed = true
			continue
		}
		// Enabled is template availability metadata rather than a user-editable
		// field. Existing installations should pick up newly supported templates.
		if item.Enabled && !existing.Enabled {
			existing.Enabled = true
			changed = true
		}
		// Older builds used generic category icons for templates. Upgrade those
		// to the real product icon, while keeping deliberately chosen custom icons.
		if item.Icon != "" && (existing.Icon == "" || legacyTemplateCategoryIcons[existing.Icon]) {
			existing.Icon = item.Icon
			changed = true
		}
		if existing.Type == "generic" && (existing.Icon == "service" || existing.Icon == "program") && existing.Icon != item.Icon {
			existing.Icon = item.Icon
			changed = true
		}
		if (existing.Type == "elastic" && existing.Label == "ElasticSearch") || (existing.Type == "generic" && existing.Label == "通用程序") {
			existing.Label = item.Label
			changed = true
		}
		a.defaults[item.Type] = existing
	}
	if changed {
		_ = a.saveLocked()
	}
}

func (a *App) applyDefaults(items []domain.ManagedServiceDefaults) {
	for _, item := range items {
		a.defaults[item.Type] = item
	}
}
