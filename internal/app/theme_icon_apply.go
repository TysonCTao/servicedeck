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
	// macOS carries a PNG, which the ICO tinting path cannot recolor. Falling
	// back to the original artwork keeps the tray icon visible instead of
	// leaving the theme change without any effect.
	icon := source
	if tinted, err := tintThemeICO(source, theme.AccentColor); err == nil {
		icon = tinted
	}
	if tray != nil {
		tray.SetIcon(platform.PrepareTrayIcon(icon))
	}
	if mainWindow != nil {
		_ = platform.ApplyWindowThemeIcon(mainWindow.NativeWindow(), icon)
	}
	if compactWindow != nil {
		_ = platform.ApplyWindowThemeIcon(compactWindow.NativeWindow(), icon)
	}
	// Refresh after both windows have updated the shared Wails window class.
	// This makes Explorer discard a cached taskbar-button image and re-read the
	// new icon; only the main window is shown on the taskbar.
	if mainWindow != nil {
		platform.RefreshTaskbarIcon(mainWindow.NativeWindow())
	}
}
