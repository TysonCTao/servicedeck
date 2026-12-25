package platform

// UserDataBaseDirs returns the per-user base directories that may hold the
// ServiceDeck data root, in priority order. Callers append their own app and
// data directory names, probe each candidate for writability and skip empty
// entries, so a missing environment variable is not an error here.
func UserDataBaseDirs() []string {
	return userDataBaseDirs()
}
