//go:build darwin

package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"servicedeck/internal/i18n"
)

// LaunchUpdateReplacement writes a shell helper that waits for this process to
// exit, unpacks the downloaded zip, re-signs the bundle ad hoc (the build is not
// notarized yet), swaps the .app and relaunches it. A running bundle can be
// moved on macOS, so no reboot or in-place overwrite is needed.
func LaunchUpdateReplacement(targetPID int, archivePath, executablePath, _ string) error {
	bundle, err := appBundlePath(executablePath)
	if err != nil {
		return err
	}
	// A quarantined app launched from Downloads runs from a read-only
	// translocated copy; replacing its own path would silently do nothing.
	if isTranslocated(executablePath) {
		return errors.New(i18n.Tf(i18n.KeyUpdateTranslocated))
	}

	script := updateHelperScript(targetPID, archivePath, bundle)
	scriptFile, err := os.CreateTemp("", "servicedeck-update-*.sh")
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateCreateScriptFailed), err)
	}
	scriptPath := scriptFile.Name()
	if err := os.Chmod(scriptPath, 0o700); err != nil {
		_ = scriptFile.Close()
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteScriptFailed), err)
	}
	if _, err := scriptFile.WriteString(script); err != nil {
		_ = scriptFile.Close()
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteScriptFailed), err)
	}
	if err := scriptFile.Close(); err != nil {
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteScriptFailed), err)
	}

	command := exec.Command("/bin/sh", scriptPath)
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		_ = os.Remove(scriptPath)
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateStartHelperFailed), err)
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}

// appBundlePath walks up from the executable until it finds the enclosing .app.
// A bare binary built by `go build` has no bundle and cannot self-update.
func appBundlePath(executable string) (string, error) {
	dir := filepath.Dir(filepath.Clean(executable))
	for {
		if strings.HasSuffix(dir, ".app") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New(i18n.Tf(i18n.KeyUpdateNotInBundle))
		}
		dir = parent
	}
}

func isTranslocated(executable string) bool {
	return strings.Contains(executable, "/AppTranslocation/")
}

// updateHelperScript renders the helper. Tokens are substituted instead of
// using fmt, so the shell keeps every % and $ exactly as written.
func updateHelperScript(targetPID int, archivePath, bundle string) string {
	logPath := "~/Library/Logs/ServiceDeck/update.log"
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		logPath = filepath.Join(home, "Library", "Logs", "ServiceDeck", "update.log")
	}

	script := `#!/bin/sh
set -u
LOG=__LOG__
mkdir -p "$(dirname "$LOG")"
exec >>"$LOG" 2>&1
echo "[$(date)] update helper started"

PID=__PID__
i=0
while [ "$i" -lt 150 ]; do
  kill -0 "$PID" 2>/dev/null || break
  sleep 0.2
  i=$((i+1))
done

WORK=$(/usr/bin/mktemp -d /tmp/servicedeck-update.XXXXXX)
if ! /usr/bin/ditto -x -k __ARCHIVE__ "$WORK"; then
  echo "unpack failed"
  /usr/bin/open -n __BUNDLE__
  exit 1
fi
# BSD find on macOS has no -quit, so take the first match with head.
APP=$(/usr/bin/find "$WORK" -maxdepth 2 -name '*.app' | /usr/bin/head -n 1)
if [ -z "$APP" ]; then
  echo "no app bundle in archive"
  /usr/bin/open -n __BUNDLE__
  exit 1
fi

# The download comes from this app, so macOS did not quarantine it; clearing the
# attribute anyway keeps a manually copied bundle launchable.
/usr/bin/xattr -dr com.apple.quarantine "$APP" 2>/dev/null
if ! /usr/bin/codesign --force --deep --sign - "$APP"; then
  echo "codesign failed"
  /usr/bin/open -n __BUNDLE__
  exit 1
fi
if ! /usr/bin/codesign --verify --deep --strict "$APP"; then
  echo "codesign verification failed"
  /usr/bin/open -n __BUNDLE__
  exit 1
fi

OLD=__BUNDLE__.old.$$
if ! mv __BUNDLE__ "$OLD"; then
  echo "cannot move the installed app"
  /usr/bin/open -n __BUNDLE__
  exit 1
fi
if ! mv "$APP" __BUNDLE__; then
  echo "cannot install the new app"
  mv "$OLD" __BUNDLE__
  /usr/bin/open -n __BUNDLE__
  exit 1
fi
/usr/bin/xattr -dr com.apple.quarantine __BUNDLE__ 2>/dev/null
rm -rf "$OLD" "$WORK" __ARCHIVE__
/usr/bin/open -n __BUNDLE__
echo "update installed"
rm -f "$0"
exit 0
`

	replacements := []struct{ token, value string }{
		{"__LOG__", shellQuote(logPath)},
		{"__PID__", fmt.Sprintf("%d", targetPID)},
		{"__ARCHIVE__", shellQuote(archivePath)},
		{"__BUNDLE__", shellQuote(bundle)},
	}
	for _, replacement := range replacements {
		script = strings.ReplaceAll(script, replacement.token, replacement.value)
	}
	return script
}

// shellQuote wraps a value for safe use inside a POSIX shell command.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
