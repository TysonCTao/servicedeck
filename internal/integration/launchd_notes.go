package integration

import (
	"strings"

	"servicedeck/internal/domain"
)

// BuildLaunchdServiceNotes renders the generated note of an imported launchd
// job. The note lists the label, the arguments and the plist path so the user
// can find the definition again.
func BuildLaunchdServiceNotes(candidate domain.WindowsServiceCandidate) string {
	parts := []string{domain.LaunchdServiceNotesPrefix + candidate.Name}
	if description := strings.TrimSpace(candidate.Description); description != "" {
		parts = append(parts, description)
	}
	if path := strings.TrimSpace(candidate.DefinitionPath); path != "" {
		parts = append(parts, path)
	}
	return strings.Join(parts, "；")
}
