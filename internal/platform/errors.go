package platform

import "errors"

// Sentinel errors for capabilities that a build cannot provide. Callers map
// them to user-facing text in their own language layer, so this package never
// has to know which i18n key is current.
var (
	// ErrAutostartUnsupported reports that this build has no
	// launch-at-startup implementation.
	ErrAutostartUnsupported = errors.New("launch at startup is not supported on this platform")
	// ErrServiceControlUnsupported reports that native service control is not
	// implemented for the platform.
	ErrServiceControlUnsupported = errors.New("native service control is not supported on this platform")
	// ErrSelfUpdateUnsupported reports that the platform cannot replace its own
	// executable in place.
	ErrSelfUpdateUnsupported = errors.New("self update is not supported on this platform")
)
