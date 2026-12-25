package command

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/platform"
)

// DetectStatus probes the current state of a managed service. It returns
// "running", "starting" or "stopped".
func (r *Runner) DetectStatus(item domain.ManagedService, writeLog bool) (string, error) {
	if item.Source == domain.SourceDockerContainer {
		return r.detectDockerStatus(item, writeLog)
	}
	if domain.UsesWindowsServiceControl(item) {
		return r.detectWindowsServiceStatus(item, writeLog)
	}

	switch domain.NormalizeType(item.Type) {
	case "nginx":
		return r.detectNginxStatus(item, writeLog)
	case "docker":
		return r.detectDockerStatus(item, writeLog)
	default:
		return r.detectCommandStatus(item, writeLog)
	}
}

func (r *Runner) detectWindowsServiceStatus(item domain.ManagedService, writeLog bool) (string, error) {
	command := fmt.Sprintf(`powershell -NoProfile -Command "$svc = Get-Service -Name '%s' -ErrorAction Stop; $svc.Status"`, platform.ServiceShellName(item.ServiceName))
	var (
		statusOutput string
		err          error
	)
	if writeLog {
		statusOutput, err = r.Run(item, command, "", 10*time.Second)
	} else {
		statusOutput, err = r.RunSilent(item, command, "", 10*time.Second)
	}
	if err != nil {
		return "stopped", err
	}

	switch strings.ToLower(strings.TrimSpace(statusOutput)) {
	case "running":
		return "running", nil
	case "startpending", "stoppending", "continuepending", "pausepending":
		return "starting", nil
	case "stopped", "paused":
		return "stopped", nil
	default:
		return "stopped", fmt.Errorf("%s service status output unexpected: %s", item.Name, statusOutput)
	}
}

func (r *Runner) detectDockerStatus(item domain.ManagedService, writeLog bool) (string, error) {
	if item.Source == domain.SourceDockerContainer {
		statusOutput, err := r.RunRaw(item.StatusCommand, "", 10*time.Second)
		if err != nil {
			return "stopped", err
		}
		if strings.EqualFold(strings.TrimSpace(statusOutput), "true") {
			return "running", nil
		}
		return "stopped", nil
	}

	workdir := strings.TrimSpace(item.WorkingDir)
	if workdir == "" {
		workdir = filepath.Dir(strings.TrimSpace(item.Path))
	}

	var (
		statusOutput string
		err          error
	)
	if writeLog {
		statusOutput, err = r.Run(item, item.StatusCommand, workdir, 10*time.Second)
	} else {
		statusOutput, err = r.RunSilent(item, item.StatusCommand, workdir, 10*time.Second)
	}
	if err != nil {
		return "stopped", err
	}

	statusText := strings.ToUpper(strings.TrimSpace(statusOutput))
	switch statusText {
	case "RUNNING":
		return "running", nil
	case "STARTING":
		return "starting", nil
	case "NOT RUNNING":
		return "stopped", nil
	default:
		return "stopped", fmt.Errorf("%s docker status output unexpected: %s", item.Name, statusOutput)
	}
}

func (r *Runner) detectCommandStatus(item domain.ManagedService, writeLog bool) (string, error) {
	workdir := strings.TrimSpace(item.WorkingDir)
	if workdir == "" {
		workdir = filepath.Dir(strings.TrimSpace(item.Path))
	}

	statusCommand := strings.TrimSpace(item.StatusCommand)
	if statusCommand == "" {
		return "stopped", fmt.Errorf("%s status command is not configured", item.Name)
	}

	var err error
	if writeLog {
		_, err = r.Run(item, statusCommand, workdir, 10*time.Second)
	} else {
		_, err = r.RunSilent(item, statusCommand, workdir, 10*time.Second)
	}
	if err != nil {
		// A non-zero exit code from a status command is the normal "not running"
		// signal for tasklist/findstr and mysqladmin-style commands. Only a
		// timeout or a command that could not be started leaves the state unknown.
		if IsTimeoutError(err) || IsSetupError(err) {
			return "stopped", err
		}
		return "stopped", nil
	}
	return "running", nil
}

func (r *Runner) detectNginxStatus(item domain.ManagedService, writeLog bool) (string, error) {
	workdir := strings.TrimSpace(item.WorkingDir)
	if workdir == "" {
		workdir = filepath.Dir(strings.TrimSpace(item.Path))
	}

	var (
		statusOutput string
		statusErr    error
	)
	if writeLog {
		statusOutput, statusErr = r.RunWithAllowedExitCodes(item, item.StatusCommand, workdir, 10*time.Second, 1)
	} else {
		statusOutput, statusErr = r.RunWithAllowedExitCodesSilent(item, item.StatusCommand, workdir, 10*time.Second, 1)
	}
	if statusErr != nil {
		summary := buildNginxStatusSummary(strings.TrimSpace(item.StatusCommand), statusOutput, nil, nil)
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionNginxStatus, "", "nginx multi-check", strings.TrimSpace(item.WorkingDir), false, summary, statusErr.Error()))
		}
		return "stopped", statusErr
	}

	if strings.TrimSpace(statusOutput) == "" {
		summary := buildNginxStatusSummary(strings.TrimSpace(item.StatusCommand), statusOutput, nil, []string{"nginx process not found"})
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionNginxStatus, "", "nginx multi-check", strings.TrimSpace(item.WorkingDir), true, summary, ""))
		}
		return "stopped", nil
	}

	listeningPorts, portDetails := r.checkListeningPorts(item, writeLog)
	summary := buildNginxStatusSummary(strings.TrimSpace(item.StatusCommand), statusOutput, listeningPorts, portDetails)

	if len(item.Ports) == 0 || len(listeningPorts) > 0 {
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionNginxStatus, "", "nginx multi-check", strings.TrimSpace(item.WorkingDir), true, summary, ""))
		}
		return "running", nil
	}

	reasons := make([]string, 0, 4)
	reasons = append(reasons, fmt.Sprintf("%s status command succeeded", item.Name))

	if len(item.Ports) > 0 {
		if len(listeningPorts) == 0 {
			reasons = append(reasons, fmt.Sprintf("%s listening ports not found: %s", item.Name, strings.Join(domain.CleanPorts(item.Ports), ", ")))
		} else {
			reasons = append(reasons, fmt.Sprintf("%s detected listening ports: %s", item.Name, strings.Join(listeningPorts, ", ")))
		}
	}

	reasons = append(reasons, portDetails...)
	err := errors.New(strings.Join(domain.UniqueNonEmpty(reasons), "\n"))
	if writeLog {
		r.log(NewExecutionLog(item, domain.LogActionNginxStatus, "", "nginx multi-check", strings.TrimSpace(item.WorkingDir), false, summary, err.Error()))
	}
	return "stopped", err
}

func (r *Runner) checkListeningPorts(item domain.ManagedService, writeLog bool) ([]string, []string) {
	ports := domain.CleanPorts(item.Ports)
	if len(ports) == 0 {
		return nil, nil
	}

	listening := make([]string, 0, len(ports))
	details := make([]string, 0, len(ports))
	for _, port := range ports {
		command := fmt.Sprintf(`netstat -ano | findstr /R /C:":%s .*LISTENING"`, port)
		var (
			output string
			err    error
		)
		if writeLog {
			output, err = r.RunWithAllowedExitCodes(item, command, "", 10*time.Second, 1)
		} else {
			output, err = r.RunWithAllowedExitCodesSilent(item, command, "", 10*time.Second, 1)
		}
		if err != nil {
			details = append(details, fmt.Sprintf("port %s check failed: %v", port, err))
			continue
		}
		if strings.TrimSpace(output) == "" {
			details = append(details, fmt.Sprintf("port %s is not listening", port))
			continue
		}
		listening = append(listening, port)
		details = append(details, fmt.Sprintf("port %s is listening", port))
	}
	return listening, details
}

func buildNginxStatusSummary(statusCommand string, statusOutput string, listeningPorts []string, portDetails []string) string {
	parts := []string{fmt.Sprintf("status command: %s", statusCommand)}
	if statusOutput != "" {
		parts = append(parts, statusOutput)
	}
	if len(listeningPorts) > 0 {
		parts = append(parts, fmt.Sprintf("listening ports: %s", strings.Join(listeningPorts, ", ")))
	}
	parts = append(parts, portDetails...)
	return strings.Join(domain.UniqueNonEmpty(parts), "\n")
}
