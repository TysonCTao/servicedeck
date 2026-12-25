package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"servicedeck/internal/domain"
	"servicedeck/internal/platform"
)

const (
	dataDirName   = "servicedeck"
	dataFileName  = "service-state.json"
	exportDirName = "exports"
	// appDirName is the per-user folder that holds the fallback data directory,
	// for example %LOCALAPPDATA%\ServiceDeck\servicedeck.
	appDirName = "ServiceDeck"
	// storageProbePattern names the throwaway file used to prove that a data
	// directory accepts writes.
	storageProbePattern = ".storage-probe-*"
)

var (
	dataRootOnce sync.Once
	dataRootPath string

	storageWarningMu  sync.Mutex
	storageWarningErr error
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
	if err := os.MkdirAll(filepath.Dir(a.dataFile), platform.DataDirMode); err != nil {
		return err
	}

	payload, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.dataFile, payload, platform.DataFileMode)
}

func (a *App) storagePath() string {
	return filepath.Join(dataRootDir(), dataFileName)
}

// PrepareDataDir resolves the data root before the app state exists. main uses
// it to take the single-instance lock inside the directory that both the
// current and a second instance resolve to.
func PrepareDataDir() string {
	return dataRootDir()
}

// dataRootDir returns the root that holds every persisted artifact. It is
// resolved exactly once per process: an installation whose own directory is
// writable keeps the existing layout next to the executable, while an install
// in a read-only location (C:\Program Files, for example) moves its data to
// the per-user directory. Only Windows prefers the portable layout; macOS and
// Linux always use the per-user directory because writing next to the
// executable would land inside the .app bundle or a root-owned prefix.
func dataRootDir() string {
	dataRootOnce.Do(func() {
		primary := ""
		if platform.PreferPortableDataDir() {
			primary = executableDataDir()
		}
		dataRootPath = resolveDataRootDir(primary, fallbackDataRootDirs())
	})
	return dataRootPath
}

func executableDataDir() string {
	return filepath.Join(executableDir(), dataDirName)
}

// resolveDataRootDir picks the first writable location, preferring the
// existing directory next to the executable. When the fallback wins, the state
// file of a read-only installation is copied over once; a failed copy keeps the
// executable-relative path so that readable data is not lost.
func resolveDataRootDir(primary string, fallbacks []string) string {
	var primaryErr error
	if strings.TrimSpace(primary) != "" {
		primaryErr = ensureWritableDir(primary)
		if primaryErr == nil {
			return primary
		}
	} else {
		primaryErr = fmt.Errorf("portable data directory is disabled on this platform")
	}

	var lastErr error
	for _, candidate := range fallbacks {
		if candidate == "" {
			continue
		}
		if err := ensureWritableDir(candidate); err != nil {
			lastErr = err
			continue
		}
		if strings.TrimSpace(primary) != "" {
			if err := copyLegacyStateFile(primary, candidate); err != nil {
				recordStorageWarning(fmt.Errorf("copy %s to %s: %w", primary, candidate, err))
				// Reading the user's services from the installed location still
				// works, and a later save reports its own permission error.
				return primary
			}
		}
		return candidate
	}

	recordStorageWarning(fmt.Errorf("no writable data directory (primary %s: %v, fallback: %v)", primary, primaryErr, lastErr))
	if strings.TrimSpace(primary) == "" && len(fallbacks) > 0 {
		// Keep the most likely location so a failed save names a meaningful
		// path instead of a file relative to the working directory.
		return fallbacks[0]
	}
	return primary
}

// fallbackDataRootDirs lists the per-user candidates in priority order. The
// paths are only probed by the caller; nothing is created here.
func fallbackDataRootDirs() []string {
	var dirs []string
	seen := make(map[string]struct{}, 3)
	add := func(base string) {
		base = strings.TrimSpace(base)
		if base == "" {
			return
		}
		dir := filepath.Join(base, appDirName, dataDirName)
		key := strings.ToLower(filepath.Clean(dir))
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		dirs = append(dirs, dir)
	}

	// The platform list keeps the Windows order (%LOCALAPPDATA%, roaming
	// profile, local cache) and uses ~/Library/Application Support or
	// $XDG_DATA_HOME elsewhere.
	for _, base := range platform.UserDataBaseDirs() {
		add(base)
	}
	return dirs
}

// ensureWritableDir creates dir when needed and proves that it accepts new
// files. Stat cannot do that on Windows, where a directory may be readable but
// owned by another account.
func ensureWritableDir(dir string) error {
	if err := os.MkdirAll(dir, platform.DataDirMode); err != nil {
		return err
	}
	probe, err := os.CreateTemp(dir, storageProbePattern)
	if err != nil {
		return err
	}
	name := probe.Name()
	if err := probe.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	// The write capability is already proven; a refused cleanup must not send
	// the process to a different directory.
	_ = os.Remove(name)
	return nil
}

// copyLegacyStateFile copies the state file of a read-only installation into
// the fallback directory. The target is never overwritten, so the copy happens
// at most once and never replaces newer data written by the fallback.
func copyLegacyStateFile(legacyDir, targetDir string) error {
	source := filepath.Join(legacyDir, dataFileName)
	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.IsDir() {
		return nil
	}

	target := filepath.Join(targetDir, dataFileName)
	switch targetInfo, err := os.Stat(target); {
	case err == nil:
		if targetInfo.IsDir() {
			return fmt.Errorf("%s is a directory", target)
		}
		return nil
	case !os.IsNotExist(err):
		return err
	}

	payload, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(targetDir, platform.DataDirMode); err != nil {
		return err
	}
	return os.WriteFile(target, payload, platform.DataFileMode)
}

func recordStorageWarning(err error) {
	if err == nil {
		return
	}
	storageWarningMu.Lock()
	storageWarningErr = err
	storageWarningMu.Unlock()
	// GUI builds have no console attached, so this is a best-effort trace.
	println("ServiceDeck storage:", err.Error())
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
