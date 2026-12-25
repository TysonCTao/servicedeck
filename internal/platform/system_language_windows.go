//go:build windows

package platform

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// localeNameMaxLength mirrors LOCALE_NAME_MAX_LENGTH from winnls.h.
const localeNameMaxLength = 85

var (
	localeKernel32DLL            = windows.NewLazySystemDLL("kernel32.dll")
	procGetUserDefaultLocaleName = localeKernel32DLL.NewProc("GetUserDefaultLocaleName")
)

// SystemLanguage returns the user's default Windows locale name, such as
// "zh-CN" or "en-GB". It reports "en-US" when Windows does not return one.
func SystemLanguage() string {
	buffer := make([]uint16, localeNameMaxLength)
	written, _, _ := procGetUserDefaultLocaleName.Call(
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
	)
	if written == 0 {
		return "en-US"
	}
	name := strings.TrimSpace(windows.UTF16ToString(buffer))
	if name == "" {
		return "en-US"
	}
	return name
}
