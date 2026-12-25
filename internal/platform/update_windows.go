//go:build windows

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"servicedeck/internal/i18n"
)

const updateReplacementScript = `param(
    [int]$TargetPid,
    [string]$NewFile,
    [string]$TargetFile,
    [string]$WorkingDir
)
$ErrorActionPreference = 'SilentlyContinue'
try { Wait-Process -Id $TargetPid -Timeout 90 -ErrorAction SilentlyContinue } catch { }
Start-Sleep -Milliseconds 500
$started = $false
for ($attempt = 0; $attempt -lt 120 -and -not $started; $attempt++) {
    try {
        Copy-Item -LiteralPath $NewFile -Destination $TargetFile -Force -ErrorAction Stop
        $started = $true
    } catch {
        Start-Sleep -Milliseconds 500
    }
}
if ($started) {
    Remove-Item -LiteralPath $NewFile -Force -ErrorAction SilentlyContinue
}
Start-Process -FilePath $TargetFile -WorkingDirectory $WorkingDir -ErrorAction SilentlyContinue
Remove-Item -LiteralPath $PSCommandPath -Force -ErrorAction SilentlyContinue
`

// LaunchUpdateReplacement starts a hidden PowerShell helper that waits for the
// current process to exit, replaces the target executable with the downloaded
// file, and relaunches it. The current process is responsible for quitting.
func LaunchUpdateReplacement(targetPID int, newFile, targetFile, workingDir string) error {
	script, err := os.CreateTemp("", "servicedeck-update-*.ps1")
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateCreateScriptFailed), err)
	}
	scriptPath := script.Name()
	if _, err := script.WriteString(updateReplacementScript); err != nil {
		_ = script.Close()
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteScriptFailed), err)
	}
	if err := script.Close(); err != nil {
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteScriptFailed), err)
	}

	arguments := []string{
		"-NoProfile",
		"-NonInteractive",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", scriptPath,
		"-TargetPid", strconv.Itoa(targetPID),
		"-NewFile", newFile,
		"-TargetFile", targetFile,
		"-WorkingDir", workingDir,
	}
	command := exec.Command("powershell.exe", arguments...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := command.Start(); err != nil {
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateStartHelperFailed), err)
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}
