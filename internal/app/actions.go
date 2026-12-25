package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

func (a *App) StartManagedService(id string) (domain.ManagedService, error) {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	if err != nil {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}

	startCommand := a.startCommand(item)
	startDir, err := a.startDirectory(item)
	if err != nil && item.Source != domain.SourceDockerContainer {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}
	if domain.UsesWindowsServiceControl(item) {
		script := fmt.Sprintf(`Start-Service -Name '%s' -ErrorAction Stop`, platform.ServiceShellName(item.ServiceName))
		if platform.ShouldElevateServiceCommand() {
			startCommand = platform.BuildElevatedPowerShellCommand(script)
		} else {
			startCommand = fmt.Sprintf(`powershell -NoProfile -Command "%s"`, script)
		}
		startDir = ""
	}
	a.mu.RUnlock()

	var errExec error
	if shouldDetachStartCommand(item, startCommand) {
		errExec = a.runner.RunDetached(item, startCommand, startDir)
	} else {
		_, errExec = a.runner.Run(item, startCommand, startDir, 20*time.Second)
	}

	if errExec != nil {
		a.mu.Lock()
		defer a.mu.Unlock()

		current, currentErr := a.requireLocked(id)
		if currentErr != nil {
			return domain.ManagedService{}, currentErr
		}
		current.Status = "stopped"
		current.LastUpdated = a.nowLabel()
		a.managedServices[current.ID] = current
		_ = a.saveLocked()
		return domain.ManagedService{}, errExec
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	current, err := a.requireLocked(id)
	if err != nil {
		return domain.ManagedService{}, err
	}
	current.Status = "running"
	if domain.NormalizeType(item.Type) == "docker" {
		current.Status = "starting"
	}
	current.LastUpdated = a.nowLabel()
	a.managedServices[current.ID] = current
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return current, nil
}

func (a *App) StopManagedService(id string) (domain.ManagedService, error) {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	if err != nil {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}

	stopCommand := strings.TrimSpace(item.StopCommand)
	workdir, err := a.startDirectory(item)
	if err != nil && item.Source != domain.SourceDockerContainer {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}
	if domain.UsesWindowsServiceControl(item) {
		script := fmt.Sprintf(`Stop-Service -Name '%s' -ErrorAction Stop`, platform.ServiceShellName(item.ServiceName))
		if platform.ShouldElevateServiceCommand() {
			stopCommand = platform.BuildElevatedPowerShellCommand(script)
		} else {
			stopCommand = fmt.Sprintf(`powershell -NoProfile -Command "%s"`, script)
		}
		workdir = ""
	}
	a.mu.RUnlock()

	if _, err := a.runner.Run(item, stopCommand, workdir, 20*time.Second); err != nil {
		a.mu.Lock()
		defer a.mu.Unlock()

		current, currentErr := a.requireLocked(id)
		if currentErr != nil {
			return domain.ManagedService{}, currentErr
		}
		current.LastUpdated = a.nowLabel()
		a.managedServices[current.ID] = current
		_ = a.saveLocked()
		return domain.ManagedService{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	current, err := a.requireLocked(id)
	if err != nil {
		return domain.ManagedService{}, err
	}
	current.Status = "stopped"
	current.LastUpdated = a.nowLabel()
	a.managedServices[current.ID] = current
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return current, nil
}

func (a *App) ReloadManagedService(id string) (domain.ManagedService, error) {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	if err != nil {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}
	if domain.NormalizeType(item.Type) != "nginx" {
		a.mu.RUnlock()
		return domain.ManagedService{}, errors.New(i18n.Tf(i18n.KeyServiceReloadUnsupported, item.Name))
	}

	workdir, err := a.startDirectory(item)
	if err != nil {
		a.mu.RUnlock()
		return domain.ManagedService{}, err
	}
	a.mu.RUnlock()

	if _, err := a.runner.Run(item, "nginx -s reload", workdir, 20*time.Second); err != nil {
		return domain.ManagedService{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	current, err := a.requireLocked(id)
	if err != nil {
		return domain.ManagedService{}, err
	}
	current.LastUpdated = a.nowLabel()
	a.managedServices[current.ID] = current
	if err := a.saveLocked(); err != nil {
		return domain.ManagedService{}, err
	}
	return current, nil
}

func (a *App) OpenManagedServiceDirectory(id string) error {
	a.mu.RLock()
	item, err := a.requireLocked(id)
	if err != nil {
		a.mu.RUnlock()
		return err
	}
	openDir, err := a.startDirectory(item)
	a.mu.RUnlock()
	if err != nil {
		return err
	}

	if err := openDirectory(openDir); err != nil {
		a.appendLog(command.NewExecutionLog(item, domain.LogActionOpenDirectory, "", openDir, openDir, false, "", err.Error()))
		a.mu.Lock()
		_ = a.saveLocked()
		a.mu.Unlock()
		return err
	}

	a.appendLog(command.NewExecutionLog(item, domain.LogActionOpenDirectory, "", openDir, openDir, true, "directory opened", ""))
	a.mu.Lock()
	_ = a.saveLocked()
	a.mu.Unlock()
	return nil
}

func (a *App) startCommand(item domain.ManagedService) string {
	commandText := strings.TrimSpace(item.StartCommand)
	if commandText == "" {
		commandText = strings.TrimSpace(item.Path)
	}
	if commandText == "" {
		return ""
	}

	args := strings.TrimSpace(item.Args)
	if args != "" {
		commandText = commandText + " " + args
	}

	if runtime.GOOS == "windows" && shouldWrapWindowsStartCommand(item) {
		trimmedLower := strings.ToLower(strings.TrimSpace(commandText))
		if !strings.HasPrefix(trimmedLower, "start ") {
			commandText = `start "" /B ` + commandText
		}
	}
	return commandText
}

func (a *App) startDirectory(item domain.ManagedService) (string, error) {
	if item.Source == domain.SourceDockerContainer {
		return "", nil
	}
	startPath := strings.TrimSpace(item.Path)
	if startPath == "" {
		if strings.TrimSpace(item.WorkingDir) != "" {
			return strings.TrimSpace(item.WorkingDir), nil
		}
		return "", fmt.Errorf("%s missing start path", item.Name)
	}

	info, err := os.Stat(startPath)
	if err == nil && info.IsDir() {
		return startPath, nil
	}

	if strings.TrimSpace(item.WorkingDir) != "" {
		return strings.TrimSpace(item.WorkingDir), nil
	}

	return filepath.Dir(startPath), nil
}

func shouldDetachStartCommand(item domain.ManagedService, commandText string) bool {
	if domain.UsesWindowsServiceControl(item) {
		return false
	}
	if runtime.GOOS != "windows" || !shouldWrapWindowsStartCommand(item) {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(commandText)), "start ")
}

func shouldWrapWindowsStartCommand(item domain.ManagedService) bool {
	switch domain.NormalizeType(item.Type) {
	case "nginx", "mysql", domain.TypeOllama:
		return true
	default:
		return false
	}
}

func openDirectory(target string) error {
	target = strings.TrimSpace(target)
	if target == "" {
		return fmt.Errorf("missing directory")
	}

	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		target = filepath.Dir(target)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
