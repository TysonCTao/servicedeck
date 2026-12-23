//go:build !windows

package platform

import "fmt"

func BuildElevatedPowerShellCommand(script string) string {
	return fmt.Sprintf(`powershell -NoProfile -Command "%s"`, script)
}
