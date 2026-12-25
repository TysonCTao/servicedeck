package app

import (
	"errors"
	"fmt"
	"strings"

	"servicedeck/internal/domain"
)

func (a *App) requireLocked(id string) (domain.ManagedService, error) {
	item, ok := a.managedServices[strings.TrimSpace(id)]
	if !ok {
		return domain.ManagedService{}, fmt.Errorf("service %q not found", id)
	}
	return item, nil
}

func (a *App) buildManagedService(input domain.ManagedServiceInput, fallbackID string) (domain.ManagedService, error) {
	isUpdate := strings.TrimSpace(fallbackID) != ""
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.ManagedService{}, errors.New("name is required")
	}

	serviceType := domain.NormalizeType(input.Type)
	if serviceType == "" {
		serviceType = domain.NormalizeType(input.Icon)
	}
	if serviceType == "" {
		serviceType = "nginx"
	}

	defaults := a.defaults[serviceType]
	ports := domain.CleanPorts(input.Ports)
	if len(ports) == 0 {
		ports = append([]string(nil), defaults.Ports...)
	}
	if len(ports) == 0 && serviceType != "docker" {
		return domain.ManagedService{}, errors.New("at least one port is required")
	}

	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = defaults.Icon
	}
	if icon == "" {
		icon = serviceType
	}

	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = fallbackID
	}
	if id == "" {
		id = domain.Slugify(name)
	}

	path := strings.TrimSpace(input.Path)
	startCommand := strings.TrimSpace(input.StartCommand)
	statusCommand := strings.TrimSpace(input.StatusCommand)
	stopCommand := strings.TrimSpace(input.StopCommand)
	workingDir := strings.TrimSpace(input.WorkingDir)
	args := strings.TrimSpace(input.Args)
	logPath := strings.TrimSpace(input.LogPath)
	serviceName := strings.TrimSpace(input.ServiceName)
	notes := strings.TrimSpace(input.Notes)
	version := strings.TrimSpace(input.Version)

	if !isUpdate {
		path = domain.FirstNonEmpty(path, defaults.Path)
		startCommand = domain.FirstNonEmpty(startCommand, defaults.StartCommand)
		statusCommand = domain.FirstNonEmpty(statusCommand, defaults.StatusCommand)
		stopCommand = domain.FirstNonEmpty(stopCommand, defaults.StopCommand)
		workingDir = domain.FirstNonEmpty(workingDir, defaults.WorkingDir)
		args = domain.FirstNonEmpty(args, defaults.Args)
		logPath = domain.FirstNonEmpty(logPath, defaults.LogPath)
		serviceName = domain.FirstNonEmpty(serviceName, defaults.ServiceName)
		notes = domain.FirstNonEmpty(notes, defaults.Notes)
		version = domain.FirstNonEmpty(version, defaults.Version)
	}

	if input.IsService && serviceName == "" {
		return domain.ManagedService{}, errors.New("service name is required when service mode is enabled")
	}

	item := domain.ManagedService{
		ID:            id,
		Type:          serviceType,
		Name:          name,
		Version:       version,
		Icon:          icon,
		Source:        strings.TrimSpace(input.Source),
		SourceRef:     strings.TrimSpace(input.SourceRef),
		Ports:         ports,
		Path:          path,
		StartCommand:  startCommand,
		StatusCommand: statusCommand,
		StopCommand:   stopCommand,
		WorkingDir:    workingDir,
		Args:          args,
		LogPath:       logPath,
		IsService:     input.IsService,
		ServiceName:   serviceName,
		Notes:         notes,
	}

	// A service created from the Ollama template starts with the generated
	// model note, so it must stay refreshable like a discovered one.
	if serviceType == domain.TypeOllama && strings.HasPrefix(notes, domain.OllamaModelsNotesPrefix) {
		item.NotesKind = domain.NotesKindOllamaModels
	}

	return domain.EnforcePlatformDefaults(item), nil
}
