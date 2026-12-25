//go:build windows

package platform

import (
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"servicedeck/internal/i18n"
)

var (
	crypt32DLL             = windows.NewLazySystemDLL("crypt32.dll")
	kernel32DLL            = windows.NewLazySystemDLL("kernel32.dll")
	procCryptProtectData   = crypt32DLL.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32DLL.NewProc("CryptUnprotectData")
	procLocalFree          = kernel32DLL.NewProc("LocalFree")
)

// dataBlob mirrors the Win32 DATA_BLOB structure used by DPAPI.
type dataBlob struct {
	cbData uint32
	pbData *byte
}

const cryptProtectUIForbidden = 0x1

// ProtectSecret encrypts a VM password or private-key passphrase with Windows
// DPAPI (current-user scope). The returned base64 value is safe to persist.
func ProtectSecret(_ string, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	plain := []byte(value)
	input := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	var output dataBlob
	result, _, callErr := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&input)),
		0,
		0,
		0,
		0,
		cryptProtectUIForbidden,
		uintptr(unsafe.Pointer(&output)),
	)
	runtime.KeepAlive(plain)
	if result == 0 {
		if callErr != nil {
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretEncryptFailed), callErr)
		}
		return "", errors.New(i18n.Tf(i18n.KeySecretEncryptFailedNoDetail))
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(output.pbData)))
	encrypted := unsafe.Slice(output.pbData, int(output.cbData))
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// UnprotectSecret decrypts a value created by ProtectSecret for the same
// Windows user.
func UnprotectSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	encrypted, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretFormatInvalid), err)
	}
	if len(encrypted) == 0 {
		return "", nil
	}
	input := dataBlob{cbData: uint32(len(encrypted)), pbData: &encrypted[0]}
	var output dataBlob
	result, _, callErr := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&input)),
		0,
		0,
		0,
		0,
		cryptProtectUIForbidden,
		uintptr(unsafe.Pointer(&output)),
	)
	runtime.KeepAlive(encrypted)
	if result == 0 {
		if callErr != nil {
			return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeySecretDecryptFailed), callErr)
		}
		return "", errors.New(i18n.Tf(i18n.KeySecretDecryptFailedNoDetail))
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(output.pbData)))
	plain := unsafe.Slice(output.pbData, int(output.cbData))
	return string(plain), nil
}
