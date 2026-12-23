package integration

import (
	"fmt"
	"strings"

	"servicedeck/internal/domain"
)

func NormalizeWindowsServiceState(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return "running"
	case "start pending", "stop pending", "continue pending", "pause pending":
		return "starting"
	default:
		return "stopped"
	}
}

func BuildWindowsServiceNotes(candidate domain.WindowsServiceCandidate) string {
	parts := []string{
		fmt.Sprintf("%s%s", domain.WindowsServiceNotesPrefix, candidate.Name),
	}
	if strings.TrimSpace(candidate.DisplayName) != "" && candidate.DisplayName != candidate.Name {
		parts = append(parts, fmt.Sprintf("显示名称：%s", candidate.DisplayName))
	}
	if strings.TrimSpace(candidate.Description) != "" {
		parts = append(parts, candidate.Description)
	}
	return strings.Join(parts, "；")
}
