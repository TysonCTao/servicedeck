package integration

import (
	"strings"

	"servicedeck/internal/domain"
)

// systemdUnit is one row of `systemctl list-units`.
type systemdUnit struct {
	Unit        string
	LoadState   string
	ActiveState string
	SubState    string
	Description string
}

// parseSystemctlUnits reads the plain table `systemctl list-units --plain
// --no-legend` prints. A failed unit is marked with a bullet that may be a
// separate field or glued to the unit name.
func parseSystemctlUnits(output string) []systemdUnit {
	units := make([]systemdUnit, 0, 64)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimSpace(strings.TrimPrefix(line, "●"))
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if strings.EqualFold(fields[0], "UNIT") {
			continue
		}
		unit := fields[0]
		if !strings.HasSuffix(unit, ".service") {
			continue
		}
		description := ""
		if len(fields) > 4 {
			description = strings.Join(fields[4:], " ")
		}
		units = append(units, systemdUnit{
			Unit:        unit,
			LoadState:   fields[1],
			ActiveState: fields[2],
			SubState:    fields[3],
			Description: description,
		})
	}
	return units
}

// NormalizeSystemdServiceState maps systemd's active state onto the running /
// starting / stopped set the interface uses.
func NormalizeSystemdServiceState(activeState, _ string) string {
	switch strings.ToLower(strings.TrimSpace(activeState)) {
	case "active":
		return "running"
	case "activating", "reloading", "deactivating":
		return "starting"
	default:
		return "stopped"
	}
}

// buildSystemdCandidate turns a unit into the candidate shape the import flow
// understands. The scope travels in Scope so start and stop can add --user.
func buildSystemdCandidate(unit systemdUnit, scope string) domain.WindowsServiceCandidate {
	label := strings.TrimSuffix(unit.Unit, ".service")
	displayName := strings.TrimSpace(unit.Description)
	if displayName == "" {
		displayName = label
	}
	return domain.WindowsServiceCandidate{
		Name:        unit.Unit,
		DisplayName: displayName,
		State:       unit.ActiveState,
		Status:      unit.SubState,
		Type:        domain.DetectServiceType(unit.Unit + " " + displayName),
		ProgramName: displayName,
		Description: displayName,
		ServiceMode: true,
		Source:      domain.SourceSystemdService,
		Scope:       scope,
	}
}
