//go:build !darwin

package platform

// PrepareAppIcon returns the icon unchanged on platforms that take the
// application icon from the executable resources or the desktop entry.
func PrepareAppIcon(icon []byte) []byte {
	return icon
}
