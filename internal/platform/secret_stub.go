//go:build !windows && !darwin && !linux

package platform

import (
	"errors"

	"servicedeck/internal/i18n"
)

// ProtectSecret is only available on Windows, where DPAPI provides the
// per-user encryption used for virtual machine credentials.
func ProtectSecret(_ string, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return "", errors.New(i18n.Tf(i18n.KeySecretEncryptPlatformUnsupported))
}

func UnprotectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return "", errors.New(i18n.Tf(i18n.KeySecretDecryptPlatformUnsupported))
}
