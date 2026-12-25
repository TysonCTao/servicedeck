//go:build linux

package platform

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"servicedeck/internal/i18n"
)

const (
	// secretToolPrefix marks a value stored in the desktop keyring.
	secretToolPrefix = "secret://"
	// fileSecretPrefix marks a value encrypted with the per-user key file.
	fileSecretPrefix = "fileenc://"

	secretServiceName = "ServiceDeck"
	secretKeyFileName = "credentials.key"
	secretKeyLength   = 32
)

// ProtectSecret stores a credential in the desktop keyring through secret-tool
// when it is installed, and otherwise encrypts it with a per-user key file.
//
// secret-tool reads the secret from stdin, so the value never appears in the
// process list. The key file fallback keeps the feature working on minimal
// desktops without libsecret; the file is 0600, which gives the same protection
// against other local users as DPAPI does on Windows.
func ProtectSecret(key, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	account := strings.TrimSpace(key)
	if account == "" {
		return "", errors.New(i18n.Tf(i18n.KeySecretAccountRequired))
	}

	if tool, err := exec.LookPath("secret-tool"); err == nil {
		command := exec.Command(
			tool, "store", "--label", "ServiceDeck",
			"service", secretServiceName,
			"account", account,
		)
		command.Stdin = strings.NewReader(value)
		if _, err := command.CombinedOutput(); err == nil {
			return secretToolPrefix + account, nil
		}
		// A locked or missing keyring falls through to file encryption.
	}

	ciphertext, err := encryptWithKeyFile(value)
	if err != nil {
		return "", err
	}
	return fileSecretPrefix + ciphertext, nil
}

// UnprotectSecret reads a value created by ProtectSecret.
func UnprotectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	switch {
	case strings.HasPrefix(value, secretToolPrefix):
		account := strings.TrimSpace(strings.TrimPrefix(value, secretToolPrefix))
		tool, err := exec.LookPath("secret-tool")
		if err != nil {
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
		}
		output, err := exec.Command(
			tool, "lookup",
			"service", secretServiceName,
			"account", account,
		).Output()
		if err != nil {
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
		}
		return strings.TrimRight(string(output), "\r\n"), nil
	case strings.HasPrefix(value, fileSecretPrefix):
		return decryptWithKeyFile(strings.TrimPrefix(value, fileSecretPrefix))
	default:
		return "", errors.New(i18n.Tf(i18n.KeySecretFormatInvalid))
	}
}

func encryptWithKeyFile(plaintext string) (string, error) {
	key, err := loadOrCreateSecretKey()
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretEncryptFailed), err)
	}
	aead, err := newSecretCipher(key)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretEncryptFailed), err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretEncryptFailed), err)
	}
	sealed := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptWithKeyFile(encoded string) (string, error) {
	key, err := loadOrCreateSecretKey()
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
	}
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretFormatInvalid), err)
	}
	aead, err := newSecretCipher(key)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
	}
	if len(payload) < aead.NonceSize() {
		return "", errors.New(i18n.Tf(i18n.KeySecretFormatInvalid))
	}
	nonce, ciphertext := payload[:aead.NonceSize()], payload[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), err)
	}
	return string(plaintext), nil
}

func newSecretCipher(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// loadOrCreateSecretKey reads the per-user key file, creating it on first use.
func loadOrCreateSecretKey() ([]byte, error) {
	path, err := secretKeyPath()
	if err != nil {
		return nil, err
	}
	if payload, err := os.ReadFile(path); err == nil && len(payload) == secretKeyLength {
		return payload, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), DataDirMode); err != nil {
		return nil, err
	}
	key := make([]byte, secretKeyLength)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, key, DataFileMode); err != nil {
		return nil, err
	}
	return key, nil
}

// secretKeyPath places the key next to the app data directory. The file is
// private to the account, and losing it only invalidates stored credentials.
func secretKeyPath() (string, error) {
	bases := UserDataBaseDirs()
	if len(bases) == 0 || strings.TrimSpace(bases[0]) == "" {
		return "", errors.New(i18n.Tf(i18n.KeySecretEncryptFailed))
	}
	return filepath.Join(bases[0], "ServiceDeck", secretKeyFileName), nil
}
