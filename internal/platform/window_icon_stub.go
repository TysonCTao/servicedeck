//go:build !windows

package platform

import "unsafe"

// ApplyWindowThemeIcon is a no-op outside Windows.
func ApplyWindowThemeIcon(_ unsafe.Pointer, _ []byte) error {
	return nil
}

// RefreshTaskbarIcon is a no-op outside Windows.
func RefreshTaskbarIcon(_ unsafe.Pointer) {}
