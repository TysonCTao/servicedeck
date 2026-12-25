//go:build !windows

package platform

import "fmt"

// PortListeningCheckCommand prints "LISTENING" when the local port accepts a
// connection. nc -z needs no root, unlike lsof for other users' sockets.
func PortListeningCheckCommand(port string) string {
	return fmt.Sprintf(`nc -z 127.0.0.1 %s 2>/dev/null && echo LISTENING`, port)
}
