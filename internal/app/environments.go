package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
)

func (a *App) GetEnvironmentState() domain.EnvironmentState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.environmentStateLocked()
}

func (a *App) environmentStateLocked() domain.EnvironmentState {
	return domain.EnvironmentState{
		Items:         append([]domain.EnvironmentEntry(nil), a.environments...),
		LastScannedAt: a.environmentLastScannedAt,
	}
}

// DetectEnvironments refreshes automatically detected toolchains while keeping
// user-managed entries. A manual entry for the same executable takes precedence
// over a detected duplicate.
func (a *App) DetectEnvironments() (domain.EnvironmentState, error) {
	a.environmentScanMu.Lock()
	defer a.environmentScanMu.Unlock()

	detected, err := integration.DetectEnvironments()
	if err != nil {
		return domain.EnvironmentState{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	manual := make([]domain.EnvironmentEntry, 0)
	manualKeys := make(map[string]struct{})
	for _, item := range a.environments {
		if item.Source != domain.EnvironmentSourceManual {
			continue
		}
		manual = append(manual, item)
		manualKeys[environmentIdentity(item.Type, item.Executable)] = struct{}{}
	}

	merged := make([]domain.EnvironmentEntry, 0, len(detected)+len(manual))
	for _, item := range detected {
		if _, exists := manualKeys[environmentIdentity(item.Type, item.Executable)]; exists {
			continue
		}
		merged = append(merged, item)
	}
	merged = append(merged, manual...)
	a.environments = merged
	a.environmentLastScannedAt = a.nowTimestamp()
	if err := a.saveLocked(); err != nil {
		return domain.EnvironmentState{}, err
	}
	return a.environmentStateLocked(), nil
}

func (a *App) CreateEnvironment(input domain.EnvironmentInput) (domain.EnvironmentState, error) {
	entry, err := a.prepareManualEnvironment(input, "")
	if err != nil {
		return domain.EnvironmentState{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if err := ensureEnvironmentNotDuplicate(a.environments, entry, ""); err != nil {
		return domain.EnvironmentState{}, err
	}
	entry.ID = uniqueManualEnvironmentID(a.environments, entry.Type, entry.Name)
	a.environments = append(a.environments, entry)
	if err := a.saveLocked(); err != nil {
		return domain.EnvironmentState{}, err
	}
	return a.environmentStateLocked(), nil
}

func (a *App) UpdateEnvironment(input domain.EnvironmentInput) (domain.EnvironmentState, error) {
	id := strings.TrimSpace(input.ID)
	if id == "" {
		return domain.EnvironmentState{}, fmt.Errorf("environment id is required")
	}

	a.mu.RLock()
	var current domain.EnvironmentEntry
	found := false
	for _, item := range a.environments {
		if item.ID == id {
			current = item
			found = true
			break
		}
	}
	a.mu.RUnlock()
	if !found {
		return domain.EnvironmentState{}, fmt.Errorf("environment %q not found", id)
	}
	if current.Source != domain.EnvironmentSourceManual {
		return domain.EnvironmentState{}, errors.New(i18n.Tf(i18n.KeyEnvironmentAutoDetectedReadonly))
	}

	entry, err := a.prepareManualEnvironment(input, id)
	if err != nil {
		return domain.EnvironmentState{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if err := ensureEnvironmentNotDuplicate(a.environments, entry, id); err != nil {
		return domain.EnvironmentState{}, err
	}
	updated := false
	for index := range a.environments {
		if a.environments[index].ID != id {
			continue
		}
		if a.environments[index].Source != domain.EnvironmentSourceManual {
			return domain.EnvironmentState{}, errors.New(i18n.Tf(i18n.KeyEnvironmentAutoDetectedReadonly))
		}
		entry.ID = id
		a.environments[index] = entry
		updated = true
		break
	}
	if !updated {
		return domain.EnvironmentState{}, fmt.Errorf("environment %q not found", id)
	}
	if err := a.saveLocked(); err != nil {
		return domain.EnvironmentState{}, err
	}
	return a.environmentStateLocked(), nil
}

func (a *App) DeleteEnvironment(id string) (domain.EnvironmentState, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.EnvironmentState{}, fmt.Errorf("environment id is required")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	filtered := make([]domain.EnvironmentEntry, 0, len(a.environments))
	found := false
	for _, item := range a.environments {
		if item.ID != id {
			filtered = append(filtered, item)
			continue
		}
		found = true
		if item.Source != domain.EnvironmentSourceManual {
			return domain.EnvironmentState{}, errors.New(i18n.Tf(i18n.KeyEnvironmentAutoDetectedNotDeletable))
		}
	}
	if !found {
		return domain.EnvironmentState{}, fmt.Errorf("environment %q not found", id)
	}
	a.environments = filtered
	if err := a.saveLocked(); err != nil {
		return domain.EnvironmentState{}, err
	}
	return a.environmentStateLocked(), nil
}

func (a *App) OpenEnvironmentDirectory(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("environment id is required")
	}

	a.mu.RLock()
	var target string
	for _, item := range a.environments {
		if item.ID != id {
			continue
		}
		switch {
		case strings.TrimSpace(item.InstallPath) != "":
			target = strings.TrimSpace(item.InstallPath)
		case strings.TrimSpace(item.Executable) != "":
			target = filepath.Dir(strings.TrimSpace(item.Executable))
		}
		break
	}
	a.mu.RUnlock()
	if target == "" {
		return fmt.Errorf("environment %q not found", id)
	}
	return openDirectory(target)
}

func (a *App) ChooseEnvironmentExecutable(current string) (string, error) {
	current = strings.TrimSpace(current)
	if a.wailsApp == nil {
		return "", nil
	}
	defaultDirectory := ""
	if current != "" {
		if info, err := os.Stat(current); err == nil {
			if info.IsDir() {
				defaultDirectory = current
			} else {
				defaultDirectory = filepath.Dir(current)
			}
		} else if filepath.Ext(current) != "" {
			defaultDirectory = filepath.Dir(current)
		} else {
			defaultDirectory = current
		}
	}

	dialog := a.wailsApp.Dialog.OpenFile().
		SetTitle(i18n.T(a.currentLang(), i18n.KeyDialogChooseEnvironmentExecutable)).
		CanChooseFiles(true).
		CanChooseDirectories(false)
	if defaultDirectory != "" {
		dialog.SetDirectory(defaultDirectory)
	}
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}
	selected, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(selected), nil
}

func (a *App) prepareManualEnvironment(input domain.EnvironmentInput, existingID string) (domain.EnvironmentEntry, error) {
	kind := domain.NormalizeEnvironmentType(input.Type)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = domain.EnvironmentTypeLabel(kind)
	}
	executable := strings.TrimSpace(input.Executable)
	if executable == "" {
		return domain.EnvironmentEntry{}, errors.New(i18n.Tf(i18n.KeyEnvironmentExecutablePathRequired))
	}
	if absolute, err := filepath.Abs(executable); err == nil {
		executable = absolute
	}
	executable = filepath.Clean(executable)
	installPath := strings.TrimSpace(input.InstallPath)
	if installPath != "" {
		if absolute, err := filepath.Abs(installPath); err == nil {
			installPath = absolute
		}
		installPath = filepath.Clean(installPath)
	} else {
		installPath = manualEnvironmentInstallPath(kind, executable)
	}

	available := environmentPathIsFile(executable)
	version := strings.TrimSpace(input.Version)
	if version == "" && available {
		if detectedVersion, err := integration.DetectEnvironmentVersion(kind, executable); err == nil {
			version = detectedVersion
		}
	}

	entry := domain.EnvironmentEntry{
		ID:          existingID,
		Name:        name,
		Type:        kind,
		Version:     version,
		Executable:  executable,
		InstallPath: installPath,
		Source:      domain.EnvironmentSourceManual,
		Available:   available,
		Notes:       strings.TrimSpace(input.Notes),
	}
	if !available {
		entry.Error = i18n.T(a.currentLang(), i18n.KeyEnvironmentExecutableMissing)
	}
	return entry, nil
}

func ensureEnvironmentNotDuplicate(items []domain.EnvironmentEntry, candidate domain.EnvironmentEntry, ignoreID string) error {
	key := environmentIdentity(candidate.Type, candidate.Executable)
	for _, item := range items {
		if ignoreID != "" && item.ID == ignoreID {
			continue
		}
		if environmentIdentity(item.Type, item.Executable) == key {
			return errors.New(i18n.Tf(i18n.KeyEnvironmentAlreadyExists, item.Name))
		}
	}
	return nil
}

func environmentIdentity(kind, executable string) string {
	return strings.ToLower(domain.NormalizeEnvironmentType(kind)) + "|" + strings.ToLower(filepath.Clean(strings.TrimSpace(executable)))
}

func uniqueManualEnvironmentID(items []domain.EnvironmentEntry, kind, name string) string {
	base := "env-manual-" + domain.Slugify(kind+"-"+name)
	if base == "env-manual-" {
		base += "entry"
	}
	existing := make(map[string]struct{}, len(items))
	for _, item := range items {
		existing[item.ID] = struct{}{}
	}
	if _, exists := existing[base]; !exists {
		return base
	}
	for index := 2; ; index++ {
		candidate := fmt.Sprintf("%s-%d", base, index)
		if _, exists := existing[candidate]; !exists {
			return candidate
		}
	}
}

func manualEnvironmentInstallPath(kind, executable string) string {
	dir := filepath.Dir(filepath.Clean(executable))
	base := strings.ToLower(filepath.Base(dir))
	if base == "bin" || (domain.NormalizeEnvironmentType(kind) == domain.EnvironmentTypeGit && base == "cmd") {
		return filepath.Dir(dir)
	}
	return dir
}

func environmentPathIsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
