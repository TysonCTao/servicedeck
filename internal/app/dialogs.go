package app

import (
	"os"
	"path/filepath"
	"strings"

	"servicedeck/internal/i18n"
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
		SetTitle(i18n.T(a.currentLang(), i18n.KeyDialogChooseInstallDirectory)).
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
