package app

import "servicedeck/internal/platform"

// ApplyThemeIcons refreshes the tray and window icons for the active theme.
// Windows that do not have a native handle yet are skipped; the windows call
// this again once their runtime ready event fires.
//
//wails:ignore
func (a *App) ApplyThemeIcons() {
	a.applyThemeIcons()
}

func (a *App) applyThemeIcons() {
	a.themeIconMu.Lock()
	defer a.themeIconMu.Unlock()

	a.mu.RLock()
	source := a.appIconSource
	theme := a.themeSettings
	tray := a.tray
	mainWindow := a.mainWindow
	compactWindow := a.compactWindow
	a.mu.RUnlock()

	if len(source) == 0 {
		return
	}
	icon, err := tintThemeICO(source, theme.AccentColor)
	if err != nil {
		return
	}
	if tray != nil {
		tray.SetIcon(icon)
	}
	if mainWindow != nil {
		_ = platform.ApplyWindowThemeIcon(mainWindow.NativeWindow(), icon)
	}
	if compactWindow != nil {
		_ = platform.ApplyWindowThemeIcon(compactWindow.NativeWindow(), icon)
	}
}
