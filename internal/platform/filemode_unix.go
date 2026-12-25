//go:build !windows

package platform

// On Unix the persisted state holds credentials and the user's service
// configuration, so it is private to the account that owns it. The directory
// mode is tightened as well because its file names reveal the installed
// services.
const (
	// DataFileMode is the mode used when writing the persisted state file.
	DataFileMode = 0o600
	// DataDirMode is the mode used when creating data directories.
	DataDirMode = 0o700
)
