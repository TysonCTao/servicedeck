//go:build darwin

package platform

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"servicedeck/internal/i18n"
)

const (
	// keychainService is the generic-password service name every ServiceDeck
	// credential is stored under.
	keychainService = "ServiceDeck"
	// keychainReferencePrefix marks a persisted reference instead of a cipher.
	keychainReferencePrefix = "keychain://"
)

// ProtectSecret stores a virtual machine password in the login keychain and
// returns a reference that can be written to the state file. The account is
// derived from key, so saving the same machine again updates that item instead
// of leaving another copy behind.
//
// The value reaches `security` as an argument. macOS exposes arguments to other
// local users through ps, which is acceptable for the short lifetime of this
// command but is worth replacing with Security.framework when there is time to
// verify a cgo build.
func ProtectSecret(key, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	account := strings.TrimSpace(key)
	if account == "" {
		return "", errors.New(i18n.Tf(i18n.KeySecretAccountRequired))
	}

	output, err := exec.Command(
		"/usr/bin/security", "add-generic-password",
		"-a", account,
		"-s", keychainService,
		"-w", value,
		"-U",
	).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretEncryptFailed), err)
		}
		return "", fmt.Errorf("%s%w: %s", i18n.Tf(i18n.KeySecretEncryptFailed), err, detail)
	}
	return keychainReferencePrefix + account, nil
}

// UnprotectSecret reads a value created by ProtectSecret from the login
// keychain. macOS does not decrypt DPAPI data, so a value without the keychain
// prefix is reported as an invalid format instead of being guessed at.
func UnprotectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if !strings.HasPrefix(value, keychainReferencePrefix) {
		return "", errors.New(i18n.Tf(i18n.KeySecretFormatInvalid))
	}
	account := strings.TrimSpace(strings.TrimPrefix(value, keychainReferencePrefix))
	if account == "" {
		return "", errors.New(i18n.Tf(i18n.KeySecretFormatInvalid))
	}

	output, err := exec.Command(
		"/usr/bin/security", "find-generic-password",
		"-a", account,
		"-s", keychainService,
		"-w",
	).Output()
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
	}
	return strings.TrimRight(string(output), "\r\n"), nil
}
