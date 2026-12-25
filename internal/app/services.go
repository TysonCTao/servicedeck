package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

func (a *App) ListManagedServices() domain.AppState {
	a.mu.RLock()
	state := a.snapshotLocked()
	a.mu.RUnlock()

	containers, err := a.listDockerContainers()
	if err == nil {
		state.DockerContainers = containers
	}
	state.VirtualMachines = sanitizeVirtualMachines(state.VirtualMachines)
	return state
}

func (a *App) GetSettings() domain.SettingsState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return domain.SettingsState{
		Defaults:         a.defaultsSliceLocked(),
		BasicSettings:    a.basicSettings,
		Theme:            a.themeSettings,
		DataFile:         a.dataFile,
		Logs:             a.logsSliceLocked(),
		LastUpdated:      a.nowLabel(),
		ResolvedLanguage: string(a.lang),
		Capabilities:     capabilities(),
	}
}

func (a *App) CreateManagedService(input domain.ManagedServiceInput) (domain.ManagedService, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	item, err := a.buildManagedService(input, "")
	if err != nil {
		return domain.ManagedService{}, err
	}
	if _, exists := a.managedServices[item.ID]; exists {
		return domain.ManagedService{}, fmt.Errorf("service %q already exists", item.Name)
	}

	item.Status = "stopped"
	item.LastUpdated = a.nowLabel()
	a.managedServices[item.ID] = item
	a.order = append(a.order, item.ID)
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return item, nil
}

func (a *App) UpdateManagedService(input domain.ManagedServiceInput) (domain.ManagedService, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if strings.TrimSpace(input.ID) == "" {
		return domain.ManagedService{}, fmt.Errorf("service id is required")
	}
	current, ok := a.managedServices[input.ID]
	if !ok {
		return domain.ManagedService{}, fmt.Errorf("service %q not found", input.ID)
	}
	if current.Source == domain.SourceDockerContainer {
		return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyServiceDockerReadonly, current.Name))
	}

	item, err := a.buildManagedService(input, input.ID)
	if err != nil {
		return domain.ManagedService{}, err
	}
	// Generated notes stay tied to their kind only while the text is untouched.
	// Editing the note by hand turns it into a plain user note that must not be
	// refreshed automatically anymore.
	if strings.TrimSpace(item.Notes) == strings.TrimSpace(current.Notes) {
		item.NotesKind = current.NotesKind
		item.NotesArgs = current.NotesArgs
	}
	item.ID = current.ID
	if strings.TrimSpace(item.Source) == "" {
		item.Source = current.Source
		item.SourceRef = current.SourceRef
	}
	item.Status = current.Status
	item.Pinned = current.Pinned
	item.StatusCheck = current.StatusCheck
	item.LastUpdated = a.nowLabel()
	a.managedServices[item.ID] = item
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return item, nil
}

func (a *App) DeleteManagedService(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("service id is required")
	}
	current, ok := a.managedServices[id]
	if !ok {
		return fmt.Errorf("service %q not found", id)
	}

	delete(a.managedServices, id)
	nextOrder := a.order[:0]
	for _, existingID := range a.order {
		if existingID != id {
			nextOrder = append(nextOrder, existingID)
		}
	}
	a.order = nextOrder
	if domain.NormalizeType(current.Type) == domain.TypeOllama || current.Source == domain.SourceOllamaAuto {
		if a.suppressedAutoServices == nil {
			a.suppressedAutoServices = make(map[string]struct{})
		}
		a.suppressedAutoServices[domain.NormalizeType(current.Type)] = struct{}{}
	}
	return a.saveLocked()
}

func (a *App) TogglePinned(id string) (domain.ManagedService, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	item, err := a.requireLocked(id)
	if err != nil {
		return domain.ManagedService{}, err
	}
	item.Pinned = !item.Pinned
	item.LastUpdated = a.nowLabel()
	a.managedServices[item.ID] = item
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return item, nil
}

func (a *App) SaveDefaults(input domain.ManagedServiceDefaults) (domain.ManagedServiceDefaults, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	normalized, err := domain.NormalizeDefaults(input)
	if err != nil {
		return domain.ManagedServiceDefaults{}, err
	}

	if existing, ok := a.defaults[normalized.Type]; ok {
		normalized.Enabled = existing.Enabled
		if strings.TrimSpace(normalized.Label) == "" {
			normalized.Label = existing.Label
		}
	}

	a.defaults[normalized.Type] = normalized
	if err := a.saveLocked(); err != nil {
		return domain.ManagedServiceDefaults{}, err
	}
	return normalized, nil
}

func (a *App) SaveBasicSettings(input domain.BasicSettings) (domain.BasicSettings, error) {
	a.mu.Lock()
	wasAutoCheckingUpdates := a.basicSettings.AutoCheckUpdates
	a.basicSettings = domain.NormalizeBasicSettings(input)
	settings := a.basicSettings
	if err := platform.SyncLaunchAtStartup(a.basicSettings.LaunchAtStartup, a.basicSettings.LaunchCompactOnStartup); err != nil {
		a.mu.Unlock()
		if errors.Is(err, platform.ErrAutostartUnsupported) {
			return domain.BasicSettings{}, errors.New(i18n.Tf(i18n.KeyStartupPlatformUnsupported))
		}
		return domain.BasicSettings{}, err
	}
	if err := a.saveLocked(); err != nil {
		a.mu.Unlock()
		return domain.BasicSettings{}, err
	}
	previousLang := a.lang
	lang := i18n.Resolve(a.basicSettings.Language)
	a.lang = lang
	i18n.SetCurrent(lang)
	a.mu.Unlock()

	// The tray menu and notifications are rendered by the backend, so a
	// language change has to reach them immediately, and the frontend windows
	// are told to reload their own catalog. Saving unrelated settings must not
	// re-render either surface.
	if lang != previousLang {
		a.refreshTrayMenu()
		if a.wailsApp != nil {
			a.wailsApp.Event.Emit(languageChangedEvent, string(lang))
		}
	}

	if settings.AutoCheckUpdates && !wasAutoCheckingUpdates {
		go a.runScheduledUpdateCheck()
	}
	return settings, nil
}

func (a *App) SaveThemeSettings(input domain.ThemeSettings) (domain.ThemeSettings, error) {
	theme, err := domain.ValidateThemeSettings(input)
	if err != nil {
		return domain.ThemeSettings{}, err
	}

	a.mu.Lock()
	a.themeSettings = theme
	if err := a.saveLocked(); err != nil {
		a.mu.Unlock()
		return domain.ThemeSettings{}, err
	}
	a.mu.Unlock()

	a.applyThemeIcons()
	return theme, nil
}

func (a *App) ClearLogs() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.logs = nil
	return a.saveLocked()
}

func (a *App) ExportLogs() (string, error) {
	a.mu.RLock()
	logs := a.logsSliceLocked()
	a.mu.RUnlock()

	if len(logs) == 0 {
		return "", fmt.Errorf("no logs to export")
	}

	exportDir := exportsDir()
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("execution-logs-%s.txt", time.Now().Format("20060102-150405"))
	fullpath := filepath.Join(exportDir, filename)
	if err := os.WriteFile(fullpath, []byte(command.FormatLogsForExport(logs)), 0o644); err != nil {
		return "", err
	}
	return fullpath, nil
}

func (a *App) snapshotLocked() domain.AppState {
	items := make([]domain.ManagedService, 0, len(a.order))
	lastUpdated := ""

	for _, id := range a.order {
		item, ok := a.managedServices[id]
		if !ok {
			continue
		}
		items = append(items, item)
		if item.LastUpdated > lastUpdated {
			lastUpdated = item.LastUpdated
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Pinned != items[j].Pinned {
			return items[i].Pinned
		}
		leftPriority := statusPriority(items[i].Status)
		rightPriority := statusPriority(items[j].Status)
		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	if lastUpdated == "" {
		lastUpdated = a.nowLabel()
	}

	suppressedAutoServices := make([]string, 0, len(a.suppressedAutoServices))
	for key := range a.suppressedAutoServices {
		suppressedAutoServices = append(suppressedAutoServices, key)
	}
	sort.Strings(suppressedAutoServices)

	return domain.AppState{
		SchemaVersion:            domain.StateSchemaVersion,
		Items:                    items,
		Environments:             append([]domain.EnvironmentEntry(nil), a.environments...),
		EnvironmentLastScannedAt: a.environmentLastScannedAt,
		VirtualMachines:          a.virtualMachinesSliceLocked(),
		Defaults:                 a.defaultsSliceLocked(),
		BasicSettings:            a.basicSettings,
		Theme:                    a.themeSettings,
		Logs:                     a.logsSliceLocked(),
		MainWindowPlacement:      a.mainWindowPlacement,
		CompactWindowBounds:      a.compactBounds,
		SuppressedAutoServices:   suppressedAutoServices,
		LastUpdated:              lastUpdated,
		SettingsTime:             a.nowLabel(),
	}
}

func (a *App) defaultsSliceLocked() []domain.ManagedServiceDefaults {
	defaults := make([]domain.ManagedServiceDefaults, 0, len(a.defaults))
	for _, item := range a.defaults {
		defaults = append(defaults, item)
	}

	sort.SliceStable(defaults, func(i, j int) bool {
		if defaults[i].Enabled != defaults[j].Enabled {
			return defaults[i].Enabled
		}
		return strings.ToLower(defaults[i].Label) < strings.ToLower(defaults[j].Label)
	})

	return defaults
}

func (a *App) logsSliceLocked() []domain.ExecutionLog {
	if len(a.logs) == 0 {
		return nil
	}

	logs := append([]domain.ExecutionLog(nil), a.logs...)
	sort.SliceStable(logs, func(i, j int) bool {
		return logs[i].Time > logs[j].Time
	})
	return logs
}

func (a *App) nowLabel() string {
	return a.clock().Format("15:04:05")
}

func (a *App) nowTimestamp() string {
	return a.clock().Format("2006-01-02 15:04:05")
}

func statusPriority(status string) int {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "running":
		return 0
	case "starting":
		return 1
	default:
		return 2
	}
}
