//go:build !windows

package platform

func EnsureRunAsAdministrator(args []string) error {
	_ = args
	return nil
}

func ShouldElevateServiceCommand() bool {
	return false
}
