//go:build windows

package platform

// PreferPortableDataDir reports whether the data root may live next to the
// executable. Windows keeps the portable layout existing installations already
// use; the per-user directory is only a fallback for read-only locations such
// as C:\Program Files.
func PreferPortableDataDir() bool { return true }
