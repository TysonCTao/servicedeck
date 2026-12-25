//go:build windows

package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

func buildWinRMInvokeScript(vm domain.VirtualMachine, commandText string) string {
	// The remote command is base64-encoded into the script so it can contain
	// arbitrary quoting. The password never appears in the script or command
	// line: PowerShell reads it from an environment variable.
	encodedCommand := base64.StdEncoding.EncodeToString([]byte(commandText))
	port := vm.Port
	if port <= 0 {
		if vm.UseTLS {
			port = 5986
		} else {
			port = 5985
		}
	}
	lines := []string{
		"$ErrorActionPreference='Stop'",
		"$sec = ConvertTo-SecureString $env:SD_VM_PASSWORD -AsPlainText -Force",
		"$cred = New-Object System.Management.Automation.PSCredential($env:SD_VM_USERNAME, $sec)",
		fmt.Sprintf("$remote = [scriptblock]::Create([System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('%s')))", encodedCommand),
		fmt.Sprintf("$params = @{ ComputerName = '%s'; Port = %d; Credential = $cred; ScriptBlock = $remote }", powershellSingleQuote(strings.TrimSpace(vm.Host)), port),
	}
	if vm.UseTLS {
		lines = append(lines, "$params['UseSSL'] = $true")
	}
	lines = append(lines,
		"[Console]::OutputEncoding=[System.Text.Encoding]::UTF8",
		"$OutputEncoding=[System.Text.Encoding]::UTF8",
		"try {",
		"  $result = Invoke-Command @params -ErrorAction Stop",
		"  if ($null -ne $result) { $result | Out-String }",
		"} catch {",
		"  [Console]::Error.WriteLine($_.Exception.Message)",
		"  exit 1",
		"}",
	)
	return strings.Join(lines, "\r\n")
}

func (a *App) runWinRMCommand(vm domain.VirtualMachine, password, commandText string, timeout time.Duration) (string, error) {
	if strings.TrimSpace(password) == "" {
		return "", errors.New(i18n.Tf(i18n.KeyVMWinRMPasswordRequired))
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	dir := tempDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	scriptFile, err := os.CreateTemp(dir, "servicedeck-winrm-*.ps1")
	if err != nil {
		return "", err
	}
	scriptPath := scriptFile.Name()
	defer os.Remove(scriptPath)

	script := buildWinRMInvokeScript(vm, commandText)
	if _, err := scriptFile.WriteString(script); err != nil {
		_ = scriptFile.Close()
		return "", err
	}
	if err := scriptFile.Close(); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	cmd.Env = append(os.Environ(), "SD_VM_PASSWORD="+password, "SD_VM_USERNAME="+strings.TrimSpace(vm.Username))
	platform.ApplyHiddenCommandAttrs(cmd)

	output, runErr := cmd.CombinedOutput()
	text := command.DecodeOutput(output)
	if ctx.Err() == context.DeadlineExceeded {
		return text, errors.New(i18n.Tf(i18n.KeyVMWinRMCommandTimeout))
	}
	if runErr != nil {
		if text != "" {
			return text, fmt.Errorf("%w: %s", runErr, text)
		}
		return text, runErr
	}
	return text, nil
}
