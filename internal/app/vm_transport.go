package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf16"

	sdcommand "servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
	"servicedeck/internal/remote"
)

// vmTransportError marks failures to reach or authenticate with the guest, as
// opposed to a command that ran remotely and returned a non-zero exit code.
type vmTransportError struct {
	err error
}

func (e *vmTransportError) Error() string { return e.err.Error() }
func (e *vmTransportError) Unwrap() error { return e.err }

func isVMTransportError(err error) bool {
	var target *vmTransportError
	return errors.As(err, &target)
}

func (a *App) vmCredentialSecret(vm domain.VirtualMachine) (string, error) {
	if strings.TrimSpace(vm.CredentialCipher) == "" {
		return "", nil
	}
	return platform.UnprotectSecret(vm.CredentialCipher)
}

func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func powershellSingleQuote(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func encodePowerShellForCommand(script string) string {
	encoded := utf16.Encode([]rune(script))
	raw := make([]byte, 0, len(encoded)*2)
	for _, value := range encoded {
		raw = append(raw, byte(value), byte(value>>8))
	}
	return base64.StdEncoding.EncodeToString(raw)
}

// vmPowerShellCommand prepares a PowerShell script for the selected transport.
// WinRM executes the script directly inside a remote PowerShell runspace;
// OpenSSH on Windows goes through cmd.exe, so the script must be encoded into a
// child powershell.exe invocation.
func vmPowerShellCommand(vm domain.VirtualMachine, script string) string {
	if domain.NormalizeVMProtocol(vm.Protocol) == domain.VMProtocolWinRM {
		return script
	}
	return "powershell -NoProfile -ExecutionPolicy Bypass -EncodedCommand " + encodePowerShellForCommand(script)
}

// buildRemoteCommand prefixes a working directory for shells that need it.
func buildRemoteCommand(vm domain.VirtualMachine, command string, workdir string) string {
	command = strings.TrimSpace(command)
	workdir = strings.TrimSpace(workdir)
	if workdir == "" {
		return command
	}
	if domain.NormalizeVMProtocol(vm.Protocol) == domain.VMProtocolWinRM {
		return fmt.Sprintf("Set-Location -LiteralPath '%s'; %s", powershellSingleQuote(workdir), command)
	}
	if domain.NormalizeVMGuestOS(vm.GuestOS) == domain.VMGuestWindows {
		return fmt.Sprintf(`cd /d "%s" && %s`, strings.ReplaceAll(workdir, `"`, `\"`), command)
	}
	return fmt.Sprintf("cd %s && %s", shellSingleQuote(workdir), command)
}

// runVMCommand executes a command inside a VM over SSH or WinRM. The returned
// error is wrapped as *vmTransportError when the connection/auth layer failed.
// There is intentionally no remote log-file access in this first version.
func (a *App) runVMCommandRaw(vm domain.VirtualMachine, command string, workdir string, timeout time.Duration) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", errors.New(i18n.Tf(i18n.KeyVMCommandMissing, vm.Name))
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	protocol := domain.NormalizeVMProtocol(vm.Protocol)
	// A WSL distribution is local to the Windows host. When no remote protocol
	// is configured, commands can be sent straight to that distribution through
	// wsl.exe without any guest account.
	if protocol == "" && domain.NormalizeVMProvider(vm.Provider) == domain.VMProviderWSL {
		return a.runWSLCommand(vm, command, workdir, timeout)
	}
	if protocol == "" {
		return "", &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMRemoteProtocolNotConfigured, vm.Name))}
	}
	if strings.TrimSpace(vm.Host) == "" {
		return "", &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMHostNotConfigured, vm.Name))}
	}
	if strings.TrimSpace(vm.Username) == "" {
		return "", &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMUsernameNotConfigured, vm.Name))}
	}

	secret, err := a.vmCredentialSecret(vm)
	if err != nil {
		return "", &vmTransportError{err: fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMCredentialReadFailed, vm.Name), err)}
	}

	switch protocol {
	case domain.VMProtocolSSH:
		port := vm.Port
		if port <= 0 {
			port = 22
		}
		target := remote.SSHTarget{
			Host:     vm.Host,
			Port:     port,
			Username: vm.Username,
			KeyPath:  vm.KeyPath,
			Timeout:  timeout,
		}
		authMethod := strings.ToLower(strings.TrimSpace(vm.AuthMethod))
		if authMethod == domain.VMAuthKey || (authMethod == "" && strings.TrimSpace(vm.KeyPath) != "") {
			target.Passphrase = secret
		} else {
			target.Password = secret
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		output, runErr := remote.RunSSH(ctx, target, buildRemoteCommand(vm, command, workdir))
		if runErr != nil {
			if ctx.Err() != nil {
				return output, &vmTransportError{err: fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMRemoteCommandTimeout), ctx.Err())}
			}
			if remote.IsExitError(runErr) {
				return output, runErr
			}
			return output, &vmTransportError{err: fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMSSHConnectFailed), runErr)}
		}
		return output, nil

	case domain.VMProtocolWinRM:
		output, runErr := a.runWinRMCommand(vm, secret, buildRemoteCommand(vm, command, workdir), timeout)
		if runErr != nil {
			return output, &vmTransportError{err: fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMWinRMExecFailed), runErr)}
		}
		return output, nil

	default:
		return "", &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMProtocolUnsupported, vm.Name, vm.Protocol))}
	}
}

func (a *App) runWSLCommand(vm domain.VirtualMachine, commandText string, workdir string, timeout time.Duration) (string, error) {
	distro := strings.TrimSpace(vm.ProviderRef)
	if distro == "" {
		distro = strings.TrimSpace(vm.Name)
	}
	if distro == "" {
		return "", &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMWSLDistroNotConfigured))}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := []string{"-d", distro, "--", "sh", "-lc", buildRemoteCommand(vm, commandText, workdir)}
	cmd := exec.CommandContext(ctx, "wsl.exe", args...)
	platform.ApplyHiddenCommandAttrs(cmd)
	output, runErr := cmd.CombinedOutput()
	text := sdcommand.DecodeOutput(output)
	if ctx.Err() == context.DeadlineExceeded {
		return text, &vmTransportError{err: errors.New(i18n.Tf(i18n.KeyVMWSLCommandTimeout))}
	}
	if runErr != nil {
		if text != "" {
			return text, fmt.Errorf("%s: %w\n%s", i18n.Tf(i18n.KeyVMWSLCommandFailed), runErr, text)
		}
		return text, fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyVMWSLCommandFailed), runErr)
	}
	return text, nil
}
