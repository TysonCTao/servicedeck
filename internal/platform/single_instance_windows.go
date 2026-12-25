//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procFindWindowW         = user32DLL.NewProc("FindWindowW")
	procIsWindowVisible     = user32DLL.NewProc("IsWindowVisible")
	procShowWindow          = user32DLL.NewProc("ShowWindow")
	procSetForegroundWindow = user32DLL.NewProc("SetForegroundWindow")

	singleInstanceMutex windows.Handle
)

const swRestore = 9

// AcquireSingleInstance tries to become the only running instance of the app.
// It returns true when another process already owns the named mutex. The
// handle is kept for the process lifetime so the mutex survives until exit.
// Any mutex failure other than "already exists" is treated as "not running":
// a broken primitive must never block startup.
func AcquireSingleInstance(name string) bool {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}

	handle, err := windows.CreateMutex(nil, false, namePtr)
	if err != nil {
		if handle != 0 && handle != windows.InvalidHandle {
			windows.CloseHandle(handle)
		}
		return err == windows.ERROR_ALREADY_EXISTS
	}

	singleInstanceMutex = handle
	return false
}

// FocusExistingWindow restores and activates the window of a running instance.
// It does nothing when no matching window exists.
func FocusExistingWindow() {
	hwnd := findExistingWindow()
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swRestore)
	procSetForegroundWindow.Call(hwnd)
}

// ReleaseSingleInstance closes the mutex handle held by AcquireSingleInstance.
// It is safe to call when no handle is held.
func ReleaseSingleInstance() {
	if singleInstanceMutex == 0 || singleInstanceMutex == windows.InvalidHandle {
		return
	}
	windows.CloseHandle(singleInstanceMutex)
	singleInstanceMutex = 0
}

// singleInstanceWindowTitles lists the titles of the current build's windows,
// main first. The titles are derived from InstanceName so a development build
// never activates a release window (or the other way around).
func singleInstanceWindowTitles() []string {
	name := InstanceName()
	return []string{name, name + " Compact"}
}

// findExistingWindow prefers a visible window over a hidden one: the main
// window is intentionally created hidden while the app runs in compact mode,
// so restoring it on a second launch would pop the large window over the
// overlay. The main window still wins among windows in the same state.
func findExistingWindow() uintptr {
	var hiddenCandidate uintptr
	for _, title := range singleInstanceWindowTitles() {
		hwnd := findWindowByTitle(title)
		if hwnd == 0 {
			continue
		}
		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible != 0 {
			return hwnd
		}
		if hiddenCandidate == 0 {
			hiddenCandidate = hwnd
		}
	}
	return hiddenCandidate
}

func findWindowByTitle(title string) uintptr {
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	return hwnd
}
