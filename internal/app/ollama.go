package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
)

const (
	ollamaStatusCommand = `curl.exe -fsS http://127.0.0.1:11434/api/tags >nul 2>&1`
	ollamaStopCommand   = "taskkill /F /IM \"ollama app.exe\" >nul 2>&1\r\ntaskkill /F /IM ollama.exe >nul 2>&1\r\nexit /b 0"
)

func ollamaManagedServiceFromInstallation(info integration.OllamaInstallation, id, updatedAt string) domain.ManagedService {
	installDir := strings.TrimSpace(info.InstallDirectory)
	if installDir == "" {
		installDir = filepath.Dir(info.Executable)
	}
	item := domain.ManagedService{
		ID:            id,
		Type:          domain.TypeOllama,
		Name:          "Ollama",
		Version:       info.Version,
		Icon:          "ollama",
		Source:        domain.SourceOllamaAuto,
		SourceRef:     info.Executable,
		Ports:         []string{"11434"},
		Status:        "stopped",
		Path:          info.Executable,
		StartCommand:  `"` + info.Executable + `" serve`,
		StatusCommand: ollamaStatusCommand,
		StopCommand:   ollamaStopCommand,
		WorkingDir:    installDir,
		LastUpdated:   updatedAt,
	}
	domain.SetOllamaModelsNotes(&item, info.Models)
	return item
}

func (a *App) nextOllamaServiceIDLocked() string {
	id := domain.TypeOllama
	if _, exists := a.managedServices[id]; !exists {
		return id
	}
	for index := 2; ; index++ {
		id = fmt.Sprintf("ollama-%d", index)
		if _, exists := a.managedServices[id]; !exists {
			return id
		}
	}
}

// autoImportOllamaService adds Ollama to the managed services on first launch
// (or first launch after deletion was forgotten) without requiring the user to
// fill a template. A deletion is recorded in suppressedAutoServices so it does
// not reappear on every launch.
func (a *App) autoImportOllamaService() {
	a.mu.RLock()
	if _, suppressed := a.suppressedAutoServices[domain.TypeOllama]; suppressed {
		a.mu.RUnlock()
		return
	}
	hasOllama := false
	needsVersion := false
	for _, item := range a.managedServices {
		if domain.NormalizeType(item.Type) == domain.TypeOllama {
			hasOllama = true
			if strings.TrimSpace(item.Version) == "" {
				needsVersion = true
			}
		}
	}
	a.mu.RUnlock()
	if hasOllama && !needsVersion {
		return
	}

	info, err := integration.DetectOllamaInstallation()
	if err != nil || strings.TrimSpace(info.Executable) == "" {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if _, suppressed := a.suppressedAutoServices[domain.TypeOllama]; suppressed {
		return
	}
	for id, item := range a.managedServices {
		if domain.NormalizeType(item.Type) == domain.TypeOllama && strings.TrimSpace(item.Version) == "" && strings.TrimSpace(info.Version) != "" {
			item.Version = info.Version
			item.LastUpdated = a.nowLabel()
			a.managedServices[id] = item
			_ = a.saveLocked()
		}
	}
	for _, item := range a.managedServices {
		if domain.NormalizeType(item.Type) == domain.TypeOllama {
			return
		}
	}
	id := a.nextOllamaServiceIDLocked()
	item := ollamaManagedServiceFromInstallation(info, id, a.nowLabel())
	a.managedServices[id] = item
	a.order = append(a.order, id)
	_ = a.saveLocked()
}

// ImportOllamaManagedService is the explicit "Ollama 服务" add-menu action.
// It reuses the locally detected executable, refreshes the model notes of an
// existing Ollama service, or adds a new managed service.
func (a *App) ImportOllamaManagedService() (domain.ManagedService, error) {
	info, err := integration.DetectOllamaInstallation()
	if err != nil {
		return domain.ManagedService{}, err
	}
	if strings.TrimSpace(info.Executable) == "" {
		return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyOllamaNotInstalled))
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.suppressedAutoServices == nil {
		a.suppressedAutoServices = make(map[string]struct{})
	}
	delete(a.suppressedAutoServices, domain.TypeOllama)

	for _, id := range a.order {
		item, ok := a.managedServices[id]
		if !ok || domain.NormalizeType(item.Type) != domain.TypeOllama {
			continue
		}
		domain.SetOllamaModelsNotes(&item, info.Models)
		if strings.TrimSpace(info.Version) != "" {
			item.Version = info.Version
		}
		if strings.TrimSpace(item.Path) == "" {
			item.Path = info.Executable
			item.WorkingDir = info.InstallDirectory
		}
		item.LastUpdated = a.nowLabel()
		a.managedServices[id] = item
		if err := a.saveLocked(); err != nil {
			return item, err
		}
		return item, nil
	}

	id := a.nextOllamaServiceIDLocked()
	item := ollamaManagedServiceFromInstallation(info, id, a.nowLabel())
	a.managedServices[id] = item
	a.order = append(a.order, id)
	if err := a.saveLocked(); err != nil {
		return item, err
	}
	return item, nil
}

func (a *App) ollamaModels(executable string) []string {
	models, err := integration.ListOllamaModels(executable)
	if err != nil {
		return nil
	}
	return models
}
