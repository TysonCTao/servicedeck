//go:build windows

package platform

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

type windowThemeIcon struct {
	big   w32.HICON
	small w32.HICON
}

var (
	windowThemeIconMu      sync.Mutex
	windowThemeIconHandles = make(map[uintptr]windowThemeIcon)
)

// ApplyWindowThemeIcon replaces a native window's large icon (used by the
// taskbar and Alt-Tab) and small icon (used by the title bar). Handles created
// by an earlier call for the same window are released, so changing the theme
// repeatedly does not leak icon handles.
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

	windowThemeIconMu.Lock()
	defer windowThemeIconMu.Unlock()

	w32.SendMessage(w32.HWND(hwnd), w32.WM_SETICON, w32.ICON_BIG, uintptr(big))
	w32.SendMessage(w32.HWND(hwnd), w32.WM_SETICON, w32.ICON_SMALL, uintptr(small))

	if previous, ok := windowThemeIconHandles[hwnd]; ok {
		if previous.big != 0 {
			w32.DestroyIcon(previous.big)
		}
		if previous.small != 0 {
			w32.DestroyIcon(previous.small)
		}
	}
	windowThemeIconHandles[hwnd] = windowThemeIcon{big: big, small: small}
	return nil
}
