package integration

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"servicedeck/internal/domain"
)

// launchdJob is one row of `launchctl list`: the label, the current PID (-1 when
// the job is not running) and the last exit status.
type launchdJob struct {
	Label          string
	PID            int
	LastExitStatus int
}

// launchdDefinition is the subset of a launchd plist ServiceDeck needs. plutil
// converts the plist to JSON on macOS, so the fields come from that form.
type launchdDefinition struct {
	Label            string   `json:"Label"`
	Program          string   `json:"Program"`
	ProgramArguments []string `json:"ProgramArguments"`
	Disabled         bool     `json:"Disabled"`
}

// parseLaunchctlList reads the tab-separated table printed by `launchctl list`.
// The first line is a header; the PID column is "-" for a loaded job that is not
// running. Unparseable lines are skipped so one odd job cannot hide the rest.
func parseLaunchctlList(output string) []launchdJob {
	jobs := make([]launchdJob, 0, 32)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		if strings.EqualFold(fields[0], "PID") {
			continue
		}
		label := strings.TrimSpace(fields[2])
		if label == "" {
			continue
		}
		pid := -1
		if fields[0] != "-" {
			parsed, err := strconv.Atoi(fields[0])
			if err != nil {
				continue
			}
			pid = parsed
		}
		exitStatus := 0
		if fields[1] != "-" {
			if parsed, err := strconv.Atoi(fields[1]); err == nil {
				exitStatus = parsed
			}
		}
		jobs = append(jobs, launchdJob{Label: label, PID: pid, LastExitStatus: exitStatus})
	}
	return jobs
}

// parseLaunchdPlistJSON decodes the JSON plutil prints for a plist.
func parseLaunchdPlistJSON(data []byte) (launchdDefinition, error) {
	var definition launchdDefinition
	if err := json.Unmarshal(data, &definition); err != nil {
		return launchdDefinition{}, err
	}
	definition.Label = strings.TrimSpace(definition.Label)
	definition.Program = strings.TrimSpace(definition.Program)
	return definition, nil
}

// launchdProgram returns the executable the job starts: Program when the plist
// sets it, otherwise the first ProgramArguments entry.
func launchdProgram(definition launchdDefinition) string {
	if program := strings.TrimSpace(definition.Program); program != "" {
		return program
	}
	for _, argument := range definition.ProgramArguments {
		argument = strings.TrimSpace(argument)
		if argument != "" {
			return argument
		}
	}
	return ""
}

// launchdDescription keeps the arguments visible in the imported service note.
func launchdDescription(definition launchdDefinition) string {
	arguments := make([]string, 0, len(definition.ProgramArguments))
	for _, argument := range definition.ProgramArguments {
		argument = strings.TrimSpace(argument)
		if argument != "" {
			arguments = append(arguments, argument)
		}
	}
	if len(arguments) > 1 {
		return strings.Join(arguments[1:], " ")
	}
	return ""
}

// buildLaunchdCandidate turns a plist definition and its current job state into
// the candidate shape the import flow already understands.
func buildLaunchdCandidate(job launchdJob, definition launchdDefinition, plistPath string) domain.WindowsServiceCandidate {
	label := strings.TrimSpace(definition.Label)
	if label == "" {
		label = strings.TrimSpace(job.Label)
	}
	program := launchdProgram(definition)

	programName := label
	if program != "" {
		if base := filepath.Base(program); base != "" && base != "." && base != "/" {
			programName = base
		}
	}

	serviceType := domain.DetectServiceType(strings.Join([]string{label, programName, program}, " "))

	state := "stopped"
	if job.PID > 0 {
		state = "running"
	}
	status := ""
	if job.PID <= 0 && job.LastExitStatus != 0 {
		status = fmt.Sprintf("exit %d", job.LastExitStatus)
	}

	installPath := ""
	if program != "" {
		installPath = filepath.Dir(program)
	}

	return domain.WindowsServiceCandidate{
		Name:           label,
		DisplayName:    label,
		State:          state,
		Status:         status,
		Type:           serviceType,
		ProgramName:    programName,
		InstallPath:    installPath,
		Executable:     program,
		Description:    launchdDescription(definition),
		ServiceMode:    true,
		Source:         domain.SourceLaunchdService,
		DefinitionPath: plistPath,
	}
}

// launchdLabelFromPath derives a label from a plist file name. It is only used
// when the plist does not declare its own Label.
func launchdLabelFromPath(path string) string {
	base := filepath.Base(strings.TrimSpace(path))
	return strings.TrimSuffix(base, filepath.Ext(base))
}
