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
$logFile = Join-Path $env:TEMP 'servicedeck-update-helper.log'
function Write-HelperLog([string]$message) {
    try { Add-Content -LiteralPath $logFile -Value ("[{0}] {1}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $message) -Encoding UTF8 } catch { }
}
Write-HelperLog "helper started: pid=$TargetPid file=$TargetFile"
try { Wait-Process -Id $TargetPid -Timeout 20 -ErrorAction SilentlyContinue } catch { }
# If quitting got stuck (or an older build has several instances), stop any
# process still running from the target path so Windows releases the file.
for ($round = 0; $round -lt 60; $round++) {
    $running = @(Get-Process -Name ([System.IO.Path]::GetFileNameWithoutExtension($TargetFile)) -ErrorAction SilentlyContinue | Where-Object {
        try { $_.Path -ieq $TargetFile } catch { $false }
    })
    if ($running.Count -eq 0) { break }
    foreach ($process in $running) {
        Write-HelperLog "stopping remaining process: $($process.Id)"
        Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
    }
    Start-Sleep -Milliseconds 500
}
$backup = $TargetFile + '.update-backup'
$started = $false
for ($attempt = 0; $attempt -lt 120 -and -not $started; $attempt++) {
    try {
        Copy-Item -LiteralPath $NewFile -Destination $TargetFile -Force -ErrorAction Stop
        $started = $true
        break
    } catch {
        # A running executable cannot be overwritten, but it can usually be
        # renamed in place. Move it aside, then put the new binary at its path.
        try {
            if (Test-Path -LiteralPath $TargetFile) {
                Move-Item -LiteralPath $TargetFile -Destination $backup -Force -ErrorAction Stop
                Copy-Item -LiteralPath $NewFile -Destination $TargetFile -Force -ErrorAction Stop
                $started = $true
                break
            }
        } catch {
            if ((Test-Path -LiteralPath $backup) -and -not (Test-Path -LiteralPath $TargetFile)) {
                try { Move-Item -LiteralPath $backup -Destination $TargetFile -Force -ErrorAction Stop } catch { }
            }
        }
    }
    Start-Sleep -Milliseconds 500
}
if ($started) {
    Write-HelperLog "replacement succeeded: $TargetFile"
    Remove-Item -LiteralPath $backup -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $NewFile -Force -ErrorAction SilentlyContinue
    Start-Process -FilePath $TargetFile -WorkingDirectory $WorkingDir -ErrorAction SilentlyContinue
} else {
    Write-HelperLog "replacement failed: $TargetFile"
    # Do not silently restart the old executable after a failed replacement.
    try {
        Add-Type -AssemblyName PresentationFramework
        [System.Windows.MessageBox]::Show('ServiceDeck 更新失败：无法替换程序文件。请确认程序目录可写后重试。', 'ServiceDeck', 'OK', 'Error') | Out-Null
    } catch { }
}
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
	// Windows PowerShell 5.1 reads BOM-less scripts as ANSI. The helper contains
	// localized failure text, so write a UTF-8 BOM to keep it valid on every
	// PowerShell version.
	if _, err := script.WriteString("\uFEFF" + updateReplacementScript); err != nil {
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
