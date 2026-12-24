//go:build !windows

package platform

import "fmt"

// ProtectSecret is only available on Windows, where DPAPI provides the
// per-user encryption used for virtual machine credentials.
func ProtectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return "", fmt.Errorf("服务器凭据加密仅在 Windows 上可用")
}

func UnprotectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return "", fmt.Errorf("服务器凭据解密仅在 Windows 上可用")
}
