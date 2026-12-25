//go:build windows

package platform

import (
	"errors"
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
