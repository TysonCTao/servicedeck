package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"

	"servicedeck/internal/domain"
	"servicedeck/internal/platform"
)

var (
	// ErrCommandTimeout marks a command that exceeded its deadline.
	ErrCommandTimeout = errors.New("command timed out")
	// ErrCommandSetup marks a command that failed before it could be started.
	ErrCommandSetup = errors.New("command setup failed")
)

type classifiedError struct {
	err  error
	kind error
}

func (e *classifiedError) Error() string { return e.err.Error() }
func (e *classifiedError) Unwrap() error { return e.err }
func (e *classifiedError) Is(target error) bool {
	return target == e.kind
}

func classifyError(err error, kind error) error {
	if err == nil {
		return nil
	}
	return &classifiedError{err: err, kind: kind}
}

// IsTimeoutError reports whether err came from a command that timed out.
func IsTimeoutError(err error) bool { return errors.Is(err, ErrCommandTimeout) }

// IsSetupError reports whether err happened before the command could start.
func IsSetupError(err error) bool { return errors.Is(err, ErrCommandSetup) }

// Runner executes managed service commands and reports execution results to
// the application through AppendLog.
type Runner struct {
	TempDir   func() string
	AppendLog func(domain.ExecutionLog)
	env       []string
}

func NewRunner(tempDir func() string, appendLog func(domain.ExecutionLog)) *Runner {
	return &Runner{TempDir: tempDir, AppendLog: appendLog}
}

// SetEnv records extra environment entries for every command this runner
// starts, after the inherited ones. It is meant to be called once during
// startup, before any command has run.
func (r *Runner) SetEnv(env []string) {
	r.env = env
}

// applyEnv lets the recorded entries win over the environment inherited from
// the desktop launcher.
func (r *Runner) applyEnv(cmd *exec.Cmd) {
	if cmd == nil || len(r.env) == 0 {
		return
	}
	cmd.Env = append(os.Environ(), r.env...)
}

func (r *Runner) log(entry domain.ExecutionLog) {
	if r.AppendLog != nil {
		r.AppendLog(entry)
	}
}

func (r *Runner) Run(item domain.ManagedService, command string, workdir string, timeout time.Duration) (string, error) {
	return r.execute(item, command, workdir, timeout, true, nil)
}

func (r *Runner) RunSilent(item domain.ManagedService, command string, workdir string, timeout time.Duration) (string, error) {
	return r.execute(item, command, workdir, timeout, false, nil)
}

func (r *Runner) RunWithAllowedExitCodes(item domain.ManagedService, command string, workdir string, timeout time.Duration, allowedExitCodes ...int) (string, error) {
	return r.execute(item, command, workdir, timeout, true, allowedExitCodes)
}

func (r *Runner) RunWithAllowedExitCodesSilent(item domain.ManagedService, command string, workdir string, timeout time.Duration, allowedExitCodes ...int) (string, error) {
	return r.execute(item, command, workdir, timeout, false, allowedExitCodes)
}

// RunRaw executes a raw command without associating it with a managed service.
// It is used for discovery calls such as `docker ps` and `docker logs`.
func (r *Runner) RunRaw(command string, workdir string, timeout time.Duration, allowedExitCodes ...int) (string, error) {
	command = strings.TrimSpace(command)
	command = normalizeShellCommand(command)
	if command == "" {
		return "", fmt.Errorf("missing executable command")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd, cleanup, err := r.newShellCommand(ctx, command)
	if err != nil {
		return "", classifyError(err, ErrCommandSetup)
	}
	defer cleanup()

	if workdir != "" {
		cmd.Dir = workdir
	}

	output, err := cmd.CombinedOutput()
	text := DecodeOutput(output)
	if ctx.Err() == context.DeadlineExceeded {
		return text, classifyError(fmt.Errorf("command timed out: %s", command), ErrCommandTimeout)
	}
	if err != nil {
		if isAllowedExitCode(err, allowedExitCodes...) {
			return text, nil
		}
		if text != "" {
			return text, fmt.Errorf("command failed: %w\n%s", err, text)
		}
		return text, err
	}
	return text, nil
}

func (r *Runner) execute(item domain.ManagedService, command string, workdir string, timeout time.Duration, writeLog bool, allowedExitCodes []int) (string, error) {
	command = strings.TrimSpace(command)
	command = normalizeShellCommand(command)
	if command == "" {
		err := fmt.Errorf("%s missing executable command", item.Name)
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, "", err.Error()))
		}
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd, cleanup, err := r.newShellCommand(ctx, command)
	if err != nil {
		execErr := classifyError(fmt.Errorf("%s command setup failed: %w", item.Name, err), ErrCommandSetup)
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, "", execErr.Error()))
		}
		return "", execErr
	}
	defer cleanup()

	if workdir != "" {
		cmd.Dir = workdir
	}

	output, err := cmd.CombinedOutput()
	text := DecodeOutput(output)

	if ctx.Err() == context.DeadlineExceeded {
		execErr := classifyError(fmt.Errorf("%s command timed out: %s", item.Name, command), ErrCommandTimeout)
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, text, execErr.Error()))
		}
		return text, execErr
	}
	if err != nil {
		if isAllowedExitCode(err, allowedExitCodes...) {
			if writeLog {
				r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, true, text, ""))
			}
			return text, nil
		}
		execErr := fmt.Errorf("%s command failed: %w", item.Name, err)
		if text != "" {
			execErr = fmt.Errorf("%s command failed: %w\n%s", item.Name, err, text)
		}
		if writeLog {
			r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, text, execErr.Error()))
		}
		return text, execErr
	}

	if writeLog {
		r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, true, text, ""))
	}
	return text, nil
}

func (r *Runner) RunDetached(item domain.ManagedService, command string, workdir string) error {
	command = strings.TrimSpace(command)
	command = normalizeShellCommand(command)
	if command == "" {
		err := fmt.Errorf("%s missing executable command", item.Name)
		r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, "", err.Error()))
		return err
	}

	cmd, cleanup, err := r.newShellCommand(context.Background(), command)
	if err != nil {
		execErr := classifyError(fmt.Errorf("%s command setup failed: %w", item.Name, err), ErrCommandSetup)
		r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, "", execErr.Error()))
		return execErr
	}

	if workdir != "" {
		cmd.Dir = workdir
	}

	if err := cmd.Start(); err != nil {
		cleanup()
		execErr := fmt.Errorf("%s command failed: %w", item.Name, err)
		r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, false, "", execErr.Error()))
		return execErr
	}

	go func() {
		_ = cmd.Wait()
		cleanup()
	}()

	r.log(NewExecutionLog(item, domain.LogActionCommand, "", command, workdir, true, "detached start issued", ""))
	return nil
}

func DecodeOutput(output []byte) string {
	if len(output) == 0 {
		return ""
	}
	if utf8.Valid(output) {
		return strings.TrimSpace(string(output))
	}

	decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(output)
	if err == nil && utf8.Valid(decoded) {
		return strings.TrimSpace(string(decoded))
	}

	return strings.TrimSpace(string(output))
}

func normalizeShellCommand(command string) string {
	if runtime.GOOS == "windows" {
		command = strings.ReplaceAll(command, `\"`, `"`)
	}
	return strings.TrimSpace(command)
}

func isAllowedExitCode(err error, allowedExitCodes ...int) bool {
	if err == nil || len(allowedExitCodes) == 0 {
		return false
	}

	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ProcessState == nil {
		return false
	}

	exitCode := exitErr.ProcessState.ExitCode()
	for _, allowed := range allowedExitCodes {
		if exitCode == allowed {
			return true
		}
	}
	return false
}

func (r *Runner) newShellCommand(ctx context.Context, command string) (*exec.Cmd, func(), error) {
	if runtime.GOOS == "windows" {
		tempDir := ""
		if r.TempDir != nil {
			tempDir = r.TempDir()
		}
		if strings.TrimSpace(tempDir) == "" {
			tempDir = os.TempDir()
		}
		if err := os.MkdirAll(tempDir, 0o755); err != nil {
			return nil, func() {}, err
		}
		scriptFile, err := os.CreateTemp(tempDir, "servicedeck-*.cmd")
		if err != nil {
			return nil, func() {}, err
		}

		scriptContent := "@echo off\r\n" + command + "\r\n"
		if _, err := scriptFile.WriteString(scriptContent); err != nil {
			_ = scriptFile.Close()
			_ = os.Remove(scriptFile.Name())
			return nil, func() {}, err
		}
		if err := scriptFile.Close(); err != nil {
			_ = os.Remove(scriptFile.Name())
			return nil, func() {}, err
		}

		cleanup := func() {
			_ = os.Remove(scriptFile.Name())
		}
		cmd := exec.CommandContext(ctx, "cmd", "/D", "/C", scriptFile.Name())
		platform.ApplyHiddenCommandAttrs(cmd)
		r.applyEnv(cmd)
		return cmd, cleanup, nil
	}
	cmd := exec.CommandContext(ctx, "sh", "-lc", command)
	platform.ApplyHiddenCommandAttrs(cmd)
	r.applyEnv(cmd)
	return cmd, func() {}, nil
}

func NewExecutionLog(item domain.ManagedService, action domain.LogActionKey, actionName string, command string, workdir string, success bool, output string, errText string) domain.ExecutionLog {
	entry := domain.ExecutionLog{
		Time:        time.Now().Format("2006-01-02 15:04:05"),
		ServiceID:   item.ID,
		ServiceName: item.Name,
		ServiceType: item.Type,
		Action:      domain.LogActionText(action, actionName),
		ActionKey:   string(action),
		Command:     strings.TrimSpace(command),
		Workdir:     strings.TrimSpace(workdir),
		Success:     success,
		Output:      strings.TrimSpace(output),
		Error:       strings.TrimSpace(errText),
	}
	if name := strings.TrimSpace(actionName); name != "" {
		entry.ActionArgs = map[string]string{"name": name}
	}
	return entry
}

func FormatLogsForExport(logs []domain.ExecutionLog) string {
	var builder strings.Builder
	for _, log := range logs {
		builder.WriteString("Time: ")
		builder.WriteString(log.Time)
		builder.WriteString("\nService: ")
		builder.WriteString(log.ServiceName)
		if log.ServiceType != "" {
			builder.WriteString(" (")
			builder.WriteString(log.ServiceType)
			builder.WriteString(")")
		}
		builder.WriteString("\nAction: ")
		builder.WriteString(log.Action)
		builder.WriteString("\nSuccess: ")
		if log.Success {
			builder.WriteString("true")
		} else {
			builder.WriteString("false")
		}
		builder.WriteString("\nCommand: ")
		builder.WriteString(log.Command)
		builder.WriteString("\nWorkdir: ")
		builder.WriteString(log.Workdir)
		builder.WriteString("\nOutput:\n")
		if log.Output != "" {
			builder.WriteString(log.Output)
		} else {
			builder.WriteString("-")
		}
		builder.WriteString("\nError:\n")
		if log.Error != "" {
			builder.WriteString(log.Error)
		} else {
			builder.WriteString("-")
		}
		builder.WriteString("\n")
		builder.WriteString(strings.Repeat("-", 72))
		builder.WriteString("\n")
	}
	return builder.String()
}
