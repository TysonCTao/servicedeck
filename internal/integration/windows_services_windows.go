//go:build windows

package integration

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

type windowsServiceRecord struct {
	Name        string `json:"Name"`
	DisplayName string `json:"DisplayName"`
	State       string `json:"State"`
	Status      string `json:"Status"`
	PathName    string `json:"PathName"`
	Description string `json:"Description"`
}

// ListWindowsServiceCandidates lists identifiable Windows services that could be
// imported into ServiceDeck. The caller is responsible for filtering services
// that have already been added.
func ListWindowsServiceCandidates(r *command.Runner) ([]domain.WindowsServiceCandidate, error) {
	script := `Get-CimInstance Win32_Service | Select-Object Name,DisplayName,State,Status,PathName,Description | ConvertTo-Json -Depth 2`
	output, err := r.RunRaw(`powershell -NoProfile -Command "`+script+`"`, "", 20*time.Second)
	if err != nil {
		return nil, err
	}

	records := make([]windowsServiceRecord, 0, 32)
	trimmed := strings.TrimSpace(output)
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
			return nil, err
		}
	} else {
		var single windowsServiceRecord
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			return nil, err
		}
		records = append(records, single)
	}

	candidates := make([]domain.WindowsServiceCandidate, 0, len(records))
	for _, record := range records {
		candidate := normalizeWindowsServiceCandidate(record)
		if candidate.Name == "" || candidate.InstallPath == "" {
			continue
		}
		if candidate.Type == "" || candidate.Type == "generic" {
			continue
		}
		candidates = append(candidates, candidate)
	}

	portsByService, err := ListWindowsServiceListeningPorts(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyWindowsServicePortReadFailed), err)
	}
	for index := range candidates {
		candidates[index].Ports = append([]string(nil), portsByService[strings.ToLower(strings.TrimSpace(candidates[index].Name))]...)
	}

	return candidates, nil
}

func normalizeWindowsServiceCandidate(record windowsServiceRecord) domain.WindowsServiceCandidate {
	serviceName := strings.TrimSpace(record.Name)
	displayName := strings.TrimSpace(record.DisplayName)
	executable := extractExecutablePathFromCommandLine(record.PathName)
	installPath := guessInstallPathFromExecutable(executable)
	serviceType := domain.DetectServiceType(strings.Join([]string{
		serviceName,
		displayName,
		record.PathName,
		record.Description,
	}, " "))

	if serviceType == domain.TypeDockerApp {
		serviceType = "docker"
	}
	if serviceType == "" {
		serviceType = "generic"
	}

	programName := displayName
	if programName == "" {
		programName = serviceName
	}

	return domain.WindowsServiceCandidate{
		Name:        serviceName,
		DisplayName: displayName,
		State:       strings.TrimSpace(record.State),
		Status:      strings.TrimSpace(record.Status),
		Type:        serviceType,
		ProgramName: programName,
		InstallPath: installPath,
		Executable:  executable,
		Description: strings.TrimSpace(record.Description),
		ServiceMode: true,
	}
}

func extractExecutablePathFromCommandLine(commandLine string) string {
	value := strings.TrimSpace(commandLine)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, `"`) {
		value = strings.TrimPrefix(value, `"`)
		if index := strings.Index(value, `"`); index >= 0 {
			return strings.TrimSpace(value[:index])
		}
	}

	lower := strings.ToLower(value)
	for _, marker := range []string{".exe", ".bat", ".cmd"} {
		if index := strings.Index(lower, marker); index >= 0 {
			return strings.TrimSpace(value[:index+len(marker)])
		}
	}

	parts := strings.Fields(value)
	if len(parts) == 0 {
		return ""
	}
	return strings.TrimSpace(parts[0])
}

func guessInstallPathFromExecutable(executable string) string {
	executable = strings.TrimSpace(executable)
	if executable == "" {
		return ""
	}

	dir := filepath.Dir(executable)
	lowerDir := strings.ToLower(filepath.Clean(dir))
	switch {
	case strings.HasSuffix(lowerDir, `\bin`):
		return filepath.Dir(dir)
	case strings.HasSuffix(lowerDir, `\sbin`):
		return filepath.Dir(dir)
	case strings.Contains(lowerDir, `\bin\windows`):
		return filepath.Dir(filepath.Dir(dir))
	default:
		return dir
	}
}
