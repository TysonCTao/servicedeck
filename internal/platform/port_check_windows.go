//go:build windows

package platform

import "fmt"

// PortListeningCheckCommand prints a line when something listens on port. The
// command exits with 1 when findstr finds nothing, which callers allow.
func PortListeningCheckCommand(port string) string {
	return fmt.Sprintf(`netstat -ano | findstr /R /C:":%s .*LISTENING"`, port)
}
