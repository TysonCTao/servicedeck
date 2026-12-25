//go:build windows

package platform

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"

	"servicedeck/internal/i18n"
)

const startupRegistryValueName = "ServiceDeck"

func SyncLaunchAtStartup(enabled bool, _ bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupOpenRegistryFailed), err)
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(startupRegistryValueName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupDisableFailed), err)
		}
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupReadExecutableFailed), err)
	}

	if err := key.SetStringValue(startupRegistryValueName, `"`+executable+`"`); err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyStartupSaveFailed), err)
	}
	return nil
}
