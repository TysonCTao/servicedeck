//go:build windows

package platform

// The data root keeps the permissions earlier Windows builds used. Windows
// ignores the Unix mode bits for new files, so these values only document the
// intended ACL-equivalent and leave the existing behavior untouched.
const (
	// DataFileMode is the mode used when writing the persisted state file.
	DataFileMode = 0o644
	// DataDirMode is the mode used when creating data directories.
	DataDirMode = 0o755
)
