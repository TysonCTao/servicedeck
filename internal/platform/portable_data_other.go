//go:build !windows

package platform

// PreferPortableDataDir reports whether the data root may live next to the
// executable. On macOS the executable lives inside the .app bundle, where
// writing would break the code signature, and on Linux the binary is usually
// installed under /opt or /usr/bin. Both use the per-user data directory.
func PreferPortableDataDir() bool { return false }
