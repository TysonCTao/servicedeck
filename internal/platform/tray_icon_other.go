//go:build !darwin

package platform

// PrepareTrayIcon returns the icon unchanged on platforms whose tray picks the
// right frame from the multi-size icon itself.
func PrepareTrayIcon(icon []byte) []byte {
	return icon
}
