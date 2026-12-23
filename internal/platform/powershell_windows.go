//go:build windows

package platform

import (
	"encoding/base64"
	"fmt"
	"unicode/utf16"
)

func encodePowerShellCommand(script string) string {
	encoded := utf16.Encode([]rune(script))
	bytes := make([]byte, 0, len(encoded)*2)
	for _, value := range encoded {
		bytes = append(bytes, byte(value), byte(value>>8))
	}
	return base64.StdEncoding.EncodeToString(bytes)
}

// BuildElevatedPowerShellCommand wraps a PowerShell script so that it runs in
// an elevated PowerShell process and propagates its exit code.
func BuildElevatedPowerShellCommand(script string) string {
	inner := encodePowerShellCommand(script)
	outer := fmt.Sprintf(`$process = Start-Process PowerShell -Verb RunAs -WindowStyle Hidden -Wait -PassThru -ArgumentList '-NoProfile -ExecutionPolicy Bypass -EncodedCommand %s'; exit $process.ExitCode`, inner)
	return "powershell -NoProfile -ExecutionPolicy Bypass -EncodedCommand " + encodePowerShellCommand(outer)
}
