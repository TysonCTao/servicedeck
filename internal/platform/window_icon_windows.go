//go:build windows

package platform

import (
	"errors"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	user32DLL            = windows.NewLazySystemDLL("user32.dll")
	procSetClassLongPtrW = user32DLL.NewProc("SetClassLongPtrW")
)

const (
	gclpHIcon   = -14 // GCLP_HICON
	gclpHIconSm = -34 // GCLP_HICONSM
)

func setWindowClassIcon(hwnd uintptr, index int32, icon w32.HICON) {
	procSetClassLongPtrW.Call(hwnd, uintptr(index), uintptr(icon))
}

// ApplyWindowThemeIcon replaces a native window's large icon (used by the
// taskbar and Alt-Tab) and small icon (used by the title bar). It also updates
// the window class icon slots: on Windows 11 25H2 the taskbar reads those class
// slots for runtime icon changes and ignores WM_SETICON alone. Older HICON
// handles are intentionally kept alive for the process lifetime because the
// taskbar/Explorer may still hold a reference to them.
func ApplyWindowThemeIcon(nativeWindow unsafe.Pointer, iconData []byte) error {
	hwnd := uintptr(nativeWindow)
	if hwnd == 0 {
		return errors.New("window is not available")
	}
	if len(iconData) == 0 {
		return errors.New("icon data is empty")
	}

	big, err := w32.CreateLargeHIconFromImage(iconData)
	if err != nil {
		return err
	}
	small, err := w32.CreateSmallHIconFromImage(iconData)
	if err != nil {
		w32.DestroyIcon(big)
		return err
	}

	setWindowClassIcon(hwnd, gclpHIcon, big)
	setWindowClassIcon(hwnd, gclpHIconSm, small)
	w32.SendMessage(w32.HWND(hwnd), w32.WM_SETICON, w32.ICON_BIG, uintptr(big))
	w32.SendMessage(w32.HWND(hwnd), w32.WM_SETICON, w32.ICON_SMALL, uintptr(small))
	return nil
}

// taskbarList3 mirrors the first part of ITaskbarList3's vtable up through
// AddTab. w32 exposes the interface but not DeleteTab/AddTab, which are needed
// to make Explorer rebuild a cached taskbar button after its icon changed.
type taskbarList3 struct {
	lpVtbl *taskbarList3VTable
}

type taskbarList3VTable struct {
	QueryInterface       uintptr
	AddRef               uintptr
	Release              uintptr
	HrInit               uintptr
	AddTab               uintptr
	DeleteTab            uintptr
	ActivateTab          uintptr
	SetActiveAlt         uintptr
	MarkFullscreenWindow uintptr
}

// refreshTaskbarIcon makes Explorer rebuild the taskbar button for hwnd so it
// picks up the new window/class icons. Explorer caches the image when the
// button is first created, and on some Windows 11 builds WM_SETICON and the
// window-class icon slots alone leave that cached image unchanged.
func refreshTaskbarIcon(hwnd uintptr) {
	if hwnd == 0 || !w32.IsWindowVisible(hwnd) {
		return
	}

	// A frameless window can also make Explorer invalidate its cached frame.
	w32.SetWindowPos(w32.HWND(hwnd), 0, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOOWNERZORDER|w32.SWP_NOACTIVATE|w32.SWP_FRAMECHANGED)

	hrInit := w32.CoInitializeEx(2)                                 // COINIT_APARTMENTTHREADED
	if hrInit != 0 && hrInit != 1 && uint32(hrInit) != 0x80010106 { // S_OK / S_FALSE / RPC_E_CHANGED_MODE
		return
	}
	if hrInit == 0 || hrInit == 1 {
		defer w32.CoUninitialize()
	}

	var taskbar *taskbarList3
	if w32.CoCreateInstance(
		&w32.CLSID_TaskbarList,
		w32.CLSCTX_INPROC_SERVER,
		&w32.IID_ITaskbarList3,
		uintptr(unsafe.Pointer(&taskbar)),
	) != 0 || taskbar == nil {
		return
	}
	defer syscall.SyscallN(taskbar.lpVtbl.Release, uintptr(unsafe.Pointer(taskbar)))

	if hrInitTaskbar, _, _ := syscall.SyscallN(taskbar.lpVtbl.HrInit, uintptr(unsafe.Pointer(taskbar))); hrInitTaskbar != 0 {
		return
	}
	wasForeground := w32.GetForegroundWindow() == w32.HWND(hwnd)
	syscall.SyscallN(taskbar.lpVtbl.DeleteTab, uintptr(unsafe.Pointer(taskbar)), hwnd)
	syscall.SyscallN(taskbar.lpVtbl.AddTab, uintptr(unsafe.Pointer(taskbar)), hwnd)
	if wasForeground {
		syscall.SyscallN(taskbar.lpVtbl.ActivateTab, uintptr(unsafe.Pointer(taskbar)), hwnd)
	}
}

// RefreshTaskbarIcon asks Explorer to recreate the taskbar button for a window
// after its themed icon has been applied. It is safe to call from a background
// goroutine and is a no-op when the window is hidden.
func RefreshTaskbarIcon(nativeWindow unsafe.Pointer) {
	refreshTaskbarIcon(uintptr(nativeWindow))
}
