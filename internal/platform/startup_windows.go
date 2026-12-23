//go:build windows

package platform

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

const startupRegistryValueName = "ServiceDeck"

func SyncLaunchAtStartup(enabled bool, _ bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开开机自启注册表失败: %w", err)
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(startupRegistryValueName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("关闭开机自启失败: %w", err)
		}
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("读取程序路径失败: %w", err)
	}

	if err := key.SetStringValue(startupRegistryValueName, `"`+executable+`"`); err != nil {
		return fmt.Errorf("保存开机自启失败: %w", err)
	}
	return nil
}
