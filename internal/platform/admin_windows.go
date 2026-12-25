//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"servicedeck/internal/i18n"
)

var (
	shell32DLL       = windows.NewLazySystemDLL("shell32.dll")
	shellExecuteProc = shell32DLL.NewProc("ShellExecuteW")
)

// EnsureRunAsAdministrator relaunches the executable with elevation when it is
// not running as administrator. Development builds skip elevation.
func EnsureRunAsAdministrator(args []string) error {
	if shouldSkipElevationForDev() {
		return nil
	}

	elevated, err := isProcessElevated()
	if err != nil {
		return err
	}
	if elevated {
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyAdminReadExecutableFailed), err)
	}

	workingDir := filepath.Dir(executable)
	parameters := buildWindowsArgumentList(args)

	verbPtr, _ := windows.UTF16PtrFromString("runas")
	filePtr, _ := windows.UTF16PtrFromString(executable)
	paramPtr, _ := windows.UTF16PtrFromString(parameters)
	dirPtr, _ := windows.UTF16PtrFromString(workingDir)

	result, _, callErr := shellExecuteProc.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(filePtr)),
		uintptr(unsafe.Pointer(paramPtr)),
		uintptr(unsafe.Pointer(dirPtr)),
		1,
	)
	if result <= 32 {
		if callErr != windows.ERROR_SUCCESS && callErr != nil {
			return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyAdminRequestFailed), callErr)
		}
		return fmt.Errorf("%s%d", i18n.Tf(i18n.KeyAdminRequestFailedWithCode), result)
	}

	os.Exit(0)
	return nil
}

func isProcessElevated() (bool, error) {
	token := windows.GetCurrentProcessToken()
	return token.IsElevated(), nil
}

func ShouldElevateServiceCommand() bool {
	elevated, err := isProcessElevated()
	if err != nil {
		return false
	}
	return !elevated
}

func shouldSkipElevationForDev() bool {
	executable, err := os.Executable()
	if err != nil {
		return false
	}

	name := strings.ToLower(filepath.Base(executable))
	if strings.HasSuffix(name, "-dev.exe") {
		return true
	}

	fullpath := strings.ToLower(filepath.Clean(executable))
	if strings.Contains(fullpath, `\build\bin\`) && strings.HasSuffix(fullpath, `.exe`) {
		return true
	}

	for _, key := range []string{"FRONTEND_DEVSERVER_URL", "WAILS_DEV_SERVER", "WAILS_DEBUG", "VITE_DEV_SERVER_URL"} {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return true
		}
	}

	return false
}

func buildWindowsArgumentList(args []string) string {
	if len(args) == 0 {
		return ""
	}

	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, quoteWindowsArg(arg))
	}
	return strings.Join(quoted, " ")
}

func quoteWindowsArg(arg string) string {
	if arg == "" {
		return `""`
	}

	needsQuotes := strings.ContainsAny(arg, " \t\"")
	if !needsQuotes {
		return arg
	}

	var builder strings.Builder
	builder.WriteByte('"')
	backslashes := 0
	for _, r := range arg {
		if r == '\\' {
			backslashes++
			continue
		}
		if r == '"' {
			builder.WriteString(strings.Repeat(`\`, backslashes*2+1))
			builder.WriteRune('"')
			backslashes = 0
			continue
		}
		if backslashes > 0 {
			builder.WriteString(strings.Repeat(`\`, backslashes))
			backslashes = 0
		}
		builder.WriteRune(r)
	}
	if backslashes > 0 {
		builder.WriteString(strings.Repeat(`\`, backslashes*2))
	}
	builder.WriteByte('"')
	return builder.String()
}
