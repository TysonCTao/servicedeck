//go:build !darwin && !linux

package platform

// LoginShellEnv returns no extra environment entries. Windows GUI processes
// inherit the user PATH from the registry, so no shell lookup is needed.
func LoginShellEnv() []string {
	return nil
}
