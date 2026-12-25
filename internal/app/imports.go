package app

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
	"servicedeck/internal/syssvc"
)

func (a *App) ListDockerContainers() ([]domain.DockerContainer, error) {
	return a.listDockerContainers()
}

func (a *App) listDockerContainers() ([]domain.DockerContainer, error) {
	containers, err := integration.ListDockerContainers(a.runner)
	if err != nil {
		return nil, err
	}

	added := make(map[string]struct{})
	a.mu.Lock()
	a.dockerScanCache = append([]domain.DockerContainer(nil), containers...)
	for _, item := range a.managedServices {
		if item.Source == domain.SourceDockerContainer {
			added[strings.TrimSpace(item.SourceRef)] = struct{}{}
		}
	}
	a.mu.Unlock()

	for index := range containers {
		_, containers[index].Added = added[strings.TrimSpace(containers[index].Name)]
	}
	return containers, nil
}

func (a *App) CreateManagedServiceFromDockerContainer(ref string) (domain.ManagedService, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return domain.ManagedService{}, fmt.Errorf("docker container is required")
	}

	var container domain.DockerContainer
	found := false
	a.mu.RLock()
	for _, cached := range a.dockerScanCache {
		if strings.EqualFold(strings.TrimSpace(cached.Name), ref) || strings.EqualFold(strings.TrimSpace(cached.ID), ref) {
			container = cached
			found = true
			break
		}
	}
	a.mu.RUnlock()
	if !found {
		var err error
		container, err = integration.FindDockerContainer(a.runner, ref)
		if err != nil {
			return domain.ManagedService{}, err
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	id := domain.Slugify("docker-" + container.Name)
	if _, exists := a.managedServices[id]; exists {
		return domain.ManagedService{}, fmt.Errorf("container %q already added", container.Name)
	}

	item := domain.ManagedService{
		ID:            id,
		Type:          domain.TypeDockerApp,
		Name:          container.ProgramName,
		Version:       domain.VersionFromDockerImage(container.Image),
		Icon:          "docker",
		Source:        domain.SourceDockerContainer,
		SourceRef:     container.Name,
		Ports:         append([]string(nil), container.Ports...),
		Status:        integration.NormalizeDockerContainerState(container.State),
		Path:          "docker",
		StartCommand:  fmt.Sprintf("docker start %s", container.Name),
		StatusCommand: fmt.Sprintf(`docker inspect -f "{{.State.Running}}" %s`, container.Name),
		StopCommand:   fmt.Sprintf("docker stop %s", container.Name),
		WorkingDir:    "",
		LogPath:       fmt.Sprintf("%s %s", domain.DockerContainerLogPathLabel, container.Name),
		Notes:         fmt.Sprintf("来自Docker容器：%s (%s)", container.Name, container.Image),
		NotesKind:     domain.NotesKindDockerImport,
		NotesArgs:     []string{container.Name, container.Image},
		LastUpdated:   a.nowLabel(),
	}

	a.managedServices[item.ID] = item
	a.order = append(a.order, item.ID)
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return item, nil
}

func (a *App) ListWindowsServiceCandidates() ([]domain.WindowsServiceCandidate, error) {
	candidates, err := integration.ListWindowsServiceCandidates(a.runner)
	if err != nil {
		return nil, err
	}

	added := make(map[string]struct{})
	a.mu.Lock()
	a.windowsServiceScanCache = append([]domain.WindowsServiceCandidate(nil), candidates...)
	for _, item := range a.managedServices {
		if item.IsService && strings.TrimSpace(item.ServiceName) != "" {
			added[strings.ToLower(strings.TrimSpace(item.ServiceName))] = struct{}{}
		}
	}
	a.mu.Unlock()

	result := make([]domain.WindowsServiceCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		key := strings.ToLower(strings.TrimSpace(candidate.Name))
		_, isAdded := added[key]
		if isAdded {
			continue
		}
		candidate.Added = false
		result = append(result, candidate)
	}
	return result, nil
}

func (a *App) CreateManagedServiceFromWindowsService(name string) (domain.ManagedService, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.ManagedService{}, fmt.Errorf("service name is required")
	}

	var candidate domain.WindowsServiceCandidate
	found := false
	a.mu.RLock()
	for _, cached := range a.windowsServiceScanCache {
		if strings.EqualFold(cached.Name, name) {
			candidate = cached
			found = true
			break
		}
	}
	a.mu.RUnlock()

	if !found {
		services, err := integration.ListWindowsServiceCandidates(a.runner)
		if err != nil {
			return domain.ManagedService{}, err
		}
		for _, item := range services {
			if strings.EqualFold(item.Name, name) {
				candidate = item
				found = true
				break
			}
		}
	}
	if !found {
		// Keep the original Windows wording; other platforms use the neutral key.
		if syssvc.Current().Kind() == syssvc.KindWindowsService {
			return domain.ManagedService{}, fmt.Errorf("windows service %q not found", name)
		}
		return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyNativeServiceNotFound, name))
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, item := range a.managedServices {
		if item.IsService && strings.EqualFold(strings.TrimSpace(item.ServiceName), candidate.Name) {
			return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyServiceAlreadyImported, candidate.ProgramName))
		}
	}

	id := domain.Slugify("service-" + candidate.Name)
	if _, exists := a.managedServices[id]; exists {
		id = domain.Slugify("service-" + candidate.Name + "-" + time.Now().Format("150405"))
	}

	source := strings.TrimSpace(candidate.Source)
	if source == "" {
		source = domain.SourceWindowsService
	}
	notes, notesKind := nativeServiceNotes(candidate, source)
	sourceRef := strings.TrimSpace(candidate.DefinitionPath)
	status := integration.NormalizeWindowsServiceState(candidate.State)
	if source == domain.SourceSystemdService {
		sourceRef = strings.TrimSpace(candidate.Scope)
		status = integration.NormalizeSystemdServiceState(candidate.State, candidate.Status)
	}

	item := domain.ManagedService{
		ID:            id,
		Type:          domain.NormalizeType(candidate.Type),
		Name:          candidate.ProgramName,
		Version:       domain.InferServiceVersionFromMetadata(candidate.ProgramName, candidate.DisplayName, candidate.InstallPath, candidate.Executable),
		Icon:          domain.DefaultIconForType(candidate.Type),
		Source:        source,
		SourceRef:     sourceRef,
		Ports:         append([]string(nil), candidate.Ports...),
		Status:        status,
		Path:          candidate.InstallPath,
		StartCommand:  "",
		StatusCommand: "",
		StopCommand:   "",
		WorkingDir:    candidate.InstallPath,
		LogPath:       "",
		IsService:     true,
		ServiceName:   candidate.Name,
		Notes:         notes,
		NotesKind:     notesKind,
		NotesArgs:     []string{candidate.Name},
		LastUpdated:   a.nowLabel(),
	}
	item = domain.EnforcePlatformDefaults(item)

	a.managedServices[item.ID] = item
	a.order = append(a.order, item.ID)
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return item, nil
}

// nativeServiceNotes renders the generated note and its kind for an imported
// native service. The kind lets a later refresh rewrite the note without
// matching on localized text.
func nativeServiceNotes(candidate domain.WindowsServiceCandidate, source string) (string, string) {
	switch source {
	case domain.SourceLaunchdService:
		return integration.BuildLaunchdServiceNotes(candidate), domain.NotesKindLaunchdService
	case domain.SourceSystemdService:
		return integration.BuildSystemdServiceNotes(candidate), domain.NotesKindSystemdService
	default:
		return integration.BuildWindowsServiceNotes(candidate), domain.NotesKindWindowsService
	}
}
