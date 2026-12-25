package integration

import (
	"strings"

	"servicedeck/internal/domain"
)

// BuildSystemdServiceNotes renders the generated note of an imported systemd
// unit: its label, description and scope.
func BuildSystemdServiceNotes(candidate domain.WindowsServiceCandidate) string {
	parts := []string{domain.SystemdServiceNotesPrefix + candidate.Name}
	if description := strings.TrimSpace(candidate.Description); description != "" {
		parts = append(parts, description)
	}
	if scope := strings.TrimSpace(candidate.Scope); scope != "" {
		parts = append(parts, scope)
	}
	return strings.Join(parts, "；")
}
