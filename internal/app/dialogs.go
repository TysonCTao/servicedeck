package app

import (
	"os"
	"path/filepath"
	"strings"
)

func (a *App) ChooseInstallDirectory(current string) (string, error) {
	current = strings.TrimSpace(current)
	defaultDirectory := current

	if current != "" {
		if info, err := os.Stat(current); err == nil && !info.IsDir() {
			defaultDirectory = filepath.Dir(current)
		} else if filepath.Ext(current) != "" {
			defaultDirectory = filepath.Dir(current)
		}
	}

	if a.wailsApp == nil {
		return "", nil
	}

	dialog := a.wailsApp.Dialog.OpenFile().
		SetTitle("选择服务安装目录").
		CanChooseFiles(false).
		CanChooseDirectories(true)
	if strings.TrimSpace(defaultDirectory) != "" {
		dialog.SetDirectory(defaultDirectory)
	}
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}

	selected, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(selected), nil
}
