package app

import (
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	wailsnotifications "github.com/wailsapp/wails/v3/pkg/services/notifications"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

// languageChangedEvent is emitted after the language setting is saved so the
// other windows (notably the compact overlay) can follow the new language.
const languageChangedEvent = "servicedeck:language-changed"

// navigateViewEvent tells the main window to switch to a view. It uses the
// same event name as the compact overlay's "open settings/environments" action.
const navigateViewEvent = "servicedeck:navigate-view"

// App is the Wails service exposed to the frontend and the owner of all
// ServiceDeck state.
type App struct {
	wailsApp        *application.App
	mainWindow      *application.WebviewWindow
	compactWindow   *application.WebviewWindow
	tray            *application.SystemTray
	trayShowMain    *application.MenuItem
	trayShowCompact *application.MenuItem
	trayQuit        *application.MenuItem
	trayTooltip     string
	notifier        *wailsnotifications.NotificationService

	compactBounds                    domain.CompactWindowBounds
	compactViewCountsOverride        bool
	compactViewServiceCount          int
	compactViewEnvironmentGroupCount int
	compactMinimizedToTray           bool
	appIconSource                    []byte
	themeIconMu                      sync.Mutex
	updateStatus                     domain.UpdateStatus
	updateCheckMu                    sync.Mutex
	updateInstallMu                  sync.Mutex
	updateProgress                   domain.UpdateProgress
	updateProgressMu                 sync.Mutex
	updateCheckerOnce                sync.Once
	notifiedUpdateVersion            string
	managedServices                  map[string]domain.ManagedService
	suppressedAutoServices           map[string]struct{}
	virtualMachines                  map[string]domain.VirtualMachine
	defaults                         map[string]domain.ManagedServiceDefaults
	basicSettings                    domain.BasicSettings
	themeSettings                    domain.ThemeSettings
	lang                             i18n.Lang
	logs                             []domain.ExecutionLog
	environments                     []domain.EnvironmentEntry
	environmentLastScannedAt         string
	environmentScanMu                sync.Mutex
	order                            []string
	// Last discovery results are reused by one-click add so it does not rescan.
	dockerScanCache          []domain.DockerContainer
	windowsServiceScanCache  []domain.WindowsServiceCandidate
	clock                    func() time.Time
	dataFile                 string
	windowMode               string
	mainWindowPlacement      domain.WindowPlacement
	windowHidden             bool
	quitting                 bool
	runner                   *command.Runner
	resourceMetricsMu        sync.Mutex
	resourceMetricsCache     []domain.ServiceResourceMetrics
	resourceMetricsSampled   time.Time
	resourceMetricsSignature string
	windowsPortsMu           sync.Mutex
	windowsPortsRefreshing   bool
	windowsPortsRefreshedAt  time.Time
	mu                       sync.RWMutex
}

func New(compactBounds domain.CompactWindowBounds) *App {
	app := &App{
		compactBounds:          domain.NormalizeCompactWindowBounds(compactBounds),
		managedServices:        make(map[string]domain.ManagedService),
		suppressedAutoServices: make(map[string]struct{}),
		virtualMachines:        make(map[string]domain.VirtualMachine),
		defaults:               make(map[string]domain.ManagedServiceDefaults),
		basicSettings:          domain.DefaultBasicSettings(),
		themeSettings:          domain.DefaultThemeSettings(),
		updateStatus:           domain.UpdateStatus{CurrentVersion: domain.AppVersion},
		clock:                  time.Now,
		windowMode:             domain.LaunchModeMain,
	}

	app.dataFile = app.storagePath()
	app.runner = command.NewRunner(tempDir, app.appendLog)
	// Desktop launchers do not read the user's shell rc files, so PATH entries
	// added by Homebrew or version managers are missing until we ask the login
	// shell for its PATH.
	app.runner.SetEnv(platform.LoginShellEnv())
	app.loadSeeds(domain.SeedManagedServices(), domain.SeedDefaults())
	app.lang = i18n.Resolve(app.basicSettings.Language)
	i18n.SetCurrent(app.lang)
	app.autoImportOllamaService()

	return app
}

//wails:ignore
func (a *App) AttachApplication(wailsApp *application.App) {
	a.wailsApp = wailsApp
}

//wails:ignore
func (a *App) AttachWindows(mainWindow, compactWindow *application.WebviewWindow) {
	a.mainWindow = mainWindow
	a.compactWindow = compactWindow
}

// AttachNotifications wires the native desktop notification service.
//
//wails:ignore
func (a *App) AttachNotifications(notifier *wailsnotifications.NotificationService) {
	a.notifier = notifier
	notifier.OnNotificationResponse(func(result wailsnotifications.NotificationResult) {
		if result.Error != nil || result.Response.ID != updateNotificationID {
			return
		}
		go func() {
			a.showUpdateProgress()
			if err := a.DownloadAndInstallUpdate(); err != nil {
				a.notifyUpdateInstallFailure(err)
			}
		}()
	})
}

// showUpdateProgress opens the main window on Settings > About so the user can
// see the download progress after clicking the system update notification.
func (a *App) showUpdateProgress() {
	a.switchWindowMode(domain.LaunchModeMain)
	if a.wailsApp != nil {
		a.wailsApp.Event.Emit(navigateViewEvent, "settings:about")
	}
}

// SetupTray creates the native system tray and its menu.
//
//wails:ignore
func (a *App) SetupTray(icon []byte) {
	if a.wailsApp == nil {
		return
	}

	tray := a.wailsApp.SystemTray.New()
	if len(icon) > 0 {
		tray.SetIcon(platform.PrepareTrayIcon(icon))
	}

	lang := a.currentLang()
	menu := a.wailsApp.NewMenu()
	showMain := menu.Add(i18n.T(lang, i18n.KeyTrayShowMain))
	showMain.OnClick(func(_ *application.Context) {
		a.openMainWindowFromTray()
	})
	showCompact := menu.Add(i18n.T(lang, i18n.KeyTrayShowCompact))
	showCompact.OnClick(func(_ *application.Context) {
		a.switchWindowMode(domain.LaunchModeCompact)
	})
	menu.AddSeparator()
	quitItem := menu.Add(i18n.T(lang, i18n.KeyTrayQuit))
	quitItem.OnClick(func(_ *application.Context) {
		a.quitApplication()
	})

	tray.SetMenu(menu)
	tray.OnClick(a.handleTrayClick)

	a.mu.Lock()
	a.tray = tray
	a.trayShowMain = showMain
	a.trayShowCompact = showCompact
	a.trayQuit = quitItem
	a.appIconSource = append([]byte(nil), icon...)
	a.mu.Unlock()

	a.refreshTrayMenu()
	a.applyThemeIcons()
}

func (a *App) quitApplication() {
	a.rememberMainWindowPlacement()
	a.rememberCompactWindowBounds()

	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()

	if a.wailsApp != nil {
		a.wailsApp.Quit()
	}
}

// QuitServiceDeck exits the application from the compact overlay context menu,
// using the same clean-shutdown path as the tray menu.
func (a *App) QuitServiceDeck() error {
	a.quitApplication()
	return nil
}

func (a *App) MinimizeToTray() error {
	if a.wailsApp == nil {
		return nil
	}
	a.mu.RLock()
	mode := a.windowMode
	a.mu.RUnlock()
	if mode == domain.LaunchModeCompact {
		return nil
	}
	a.switchWindowMode(domain.LaunchModeCompact)
	return nil
}

func (a *App) RestoreMainWindow() error {
	if a.wailsApp == nil {
		return nil
	}
	a.switchWindowMode(domain.LaunchModeMain)
	return nil
}

// MinimizeCompactToTray hides the compact overlay and shows a native system
// notification explaining that it can be restored from the tray icon.
func (a *App) MinimizeCompactToTray() error {
	window := a.compactWindow
	if window == nil {
		return nil
	}

	a.mu.Lock()
	a.compactMinimizedToTray = true
	a.mu.Unlock()
	window.Hide()

	if a.notifier == nil {
		return nil
	}
	lang := a.currentLang()
	return a.notifier.SendNotification(wailsnotifications.NotificationOptions{
		ID:    "servicedeck-compact-minimized",
		Title: i18n.T(lang, i18n.KeyNotifyCompactMinimizedTitle),
		Body:  i18n.T(lang, i18n.KeyNotifyCompactMinimizedBody),
		Sound: &wailsnotifications.NotificationSound{Silent: true},
	})
}

func (a *App) openMainWindowFromTray() {
	a.switchWindowMode(domain.LaunchModeMain)
}

func (a *App) handleTrayClick() {
	a.mu.RLock()
	restoreCompact := a.compactMinimizedToTray
	a.mu.RUnlock()
	if restoreCompact {
		a.switchWindowMode(domain.LaunchModeCompact)
		return
	}
	a.openMainWindowFromTray()
}

func (a *App) switchWindowMode(mode string) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != domain.LaunchModeCompact {
		mode = domain.LaunchModeMain
	}
	if a.wailsApp == nil {
		return
	}

	a.mu.Lock()
	a.compactMinimizedToTray = false
	a.mu.Unlock()

	if mode == domain.LaunchModeCompact {
		if a.compactWindow == nil {
			return
		}
		a.rememberMainWindowPlacement()
		a.applyCompactWindowBounds(a.ensureCompactWindowBounds())
		a.hideMainWindow()
		a.compactWindow.Show()
		a.compactWindow.UnMinimise()
		a.compactWindow.Focus()
		a.SetWindowMode(true)
		return
	}

	if a.mainWindow == nil {
		return
	}
	a.rememberCompactWindowBounds()
	if a.compactWindow != nil {
		a.compactWindow.Hide()
	}
	a.showMainWindow()
	a.SetWindowMode(false)
}

// SetWindowMode sets the initial window mode. It is used by main before the
// windows are shown.
//
//wails:ignore
func (a *App) SetWindowMode(compact bool) {
	mode := domain.LaunchModeMain
	if compact {
		mode = domain.LaunchModeCompact
	}
	a.mu.Lock()
	a.windowMode = mode
	a.windowHidden = compact
	a.mu.Unlock()
	a.refreshTrayMenu()
}

// OnMainWindowClosing hides the main window to the tray instead of exiting.
//
//wails:ignore
func (a *App) OnMainWindowClosing(event *application.WindowEvent) {
	a.mu.RLock()
	quitting := a.quitting
	a.mu.RUnlock()
	if quitting {
		return
	}
	a.rememberMainWindowPlacement()
	a.hideMainWindow()
	event.Cancel()
}

// OnCompactWindowClosing restores the main window when the compact window is
// closed by the user.
//
//wails:ignore
func (a *App) OnCompactWindowClosing(event *application.WindowEvent) {
	a.mu.RLock()
	quitting := a.quitting
	a.mu.RUnlock()
	if quitting {
		return
	}
	a.rememberCompactWindowBounds()
	if a.compactWindow != nil {
		a.compactWindow.Hide()
	}
	if a.mainWindow != nil {
		a.showMainWindow()
	}
	a.SetWindowMode(false)
	event.Cancel()
}

func (a *App) hideMainWindow() {
	if a.mainWindow == nil {
		return
	}
	a.mainWindow.Hide()
	a.mu.Lock()
	a.windowHidden = true
	a.mu.Unlock()
	a.refreshTrayMenu()
}

func (a *App) showMainWindow() {
	if a.mainWindow == nil {
		return
	}
	a.mu.Lock()
	a.windowHidden = false
	a.mu.Unlock()

	window := a.mainWindow
	window.UnFullscreen()
	window.UnMaximise()
	window.SetMinSize(1200, 800)
	window.SetMaxSize(0, 0)
	window.SetSize(1280, 860)
	window.Center()
	window.SetAlwaysOnTop(true)
	window.Show()
	window.UnMinimise()
	a.refreshTrayMenu()

	go func() {
		time.Sleep(450 * time.Millisecond)
		window.SetAlwaysOnTop(false)
	}()
}

func (a *App) applyCompactWindowBounds(bounds domain.CompactWindowBounds) {
	if a.compactWindow == nil {
		return
	}
	a.compactWindow.SetSize(bounds.Width, bounds.Height)
	a.compactWindow.SetPosition(bounds.X, bounds.Y)
}

func (a *App) ensureCompactWindowBounds() domain.CompactWindowBounds {
	a.mu.RLock()
	bounds := a.compactBounds
	serviceCount := 0
	for _, service := range a.managedServices {
		if isConfirmedRunningService(service) {
			serviceCount++
		}
	}
	environmentGroups := compactEnvironmentGroupCount(a.environments)
	if a.compactViewCountsOverride {
		serviceCount = a.compactViewServiceCount
		environmentGroups = a.compactViewEnvironmentGroupCount
	}
	a.mu.RUnlock()

	areas, primary := a.compactWorkAreas()
	bounds = platform.ComputeCompactWindowBounds(bounds, areas, primary)
	heightLimit := platform.CompactWindowHeightLimit(bounds.X, bounds.Y, bounds.Width, bounds.Height, areas, primary)
	bounds.Height = domain.CompactWindowHeightForCounts(serviceCount, environmentGroups)
	if heightLimit > 0 && bounds.Height > heightLimit {
		bounds.Height = heightLimit
	}
	if bounds.Height < domain.CompactMinHeight {
		bounds.Height = domain.CompactMinHeight
	}
	bounds.X, bounds.Y = platform.SnapCompactWindowPosition(bounds.X, bounds.Y, bounds.Width, bounds.Height, areas, primary)

	a.mu.Lock()
	a.compactBounds = bounds
	a.mu.Unlock()
	return bounds
}

// compactWorkAreas returns current monitor work areas in Wails' DIP coordinate
// space. Win32 reports physical pixels, which do not match WebviewWindow
// positions on scaled displays.
func (a *App) compactWorkAreas() ([]platform.WindowWorkArea, platform.WindowWorkArea) {
	if a.wailsApp == nil || a.wailsApp.Screen == nil {
		return nil, platform.WindowWorkArea{}
	}

	screens := a.wailsApp.Screen.GetAll()
	areas := make([]platform.WindowWorkArea, 0, len(screens))
	for _, screen := range screens {
		if screen == nil {
			continue
		}
		area := platform.WindowWorkArea{
			X:      screen.WorkArea.X,
			Y:      screen.WorkArea.Y,
			Width:  screen.WorkArea.Width,
			Height: screen.WorkArea.Height,
		}
		if area.Width > 0 && area.Height > 0 {
			areas = append(areas, area)
		}
	}

	primary := platform.WindowWorkArea{}
	if screen := a.wailsApp.Screen.GetPrimary(); screen != nil {
		primary = platform.WindowWorkArea{
			X:      screen.WorkArea.X,
			Y:      screen.WorkArea.Y,
			Width:  screen.WorkArea.Width,
			Height: screen.WorkArea.Height,
		}
	}
	if (primary.Width <= 0 || primary.Height <= 0) && len(areas) > 0 {
		primary = areas[0]
	}
	return areas, primary
}

// ScheduleCompactWindowBoundsRecovery schedules a bounds recovery after the
// monitor topology or work area changes. Wails updates its screen list while
// processing the Windows display-change message, so the check is deferred
// briefly.
//
//wails:ignore
func (a *App) ScheduleCompactWindowBoundsRecovery() {
	time.AfterFunc(600*time.Millisecond, func() {
		window := a.compactWindow
		if window == nil || !window.IsVisible() {
			return
		}
		a.applyCompactWindowBounds(a.ensureCompactWindowBounds())
		a.rememberCompactWindowBounds()
	})
}

// OnCompactWindowMoved keeps the compact window inside the monitor work area,
// snaps it to an edge when it is close to one, and remembers the position for
// the next time the compact window is shown.
//
//wails:ignore
func (a *App) OnCompactWindowMoved(event *application.WindowEvent) {
	window := a.compactWindow
	if window == nil {
		return
	}

	x, y := window.Position()
	width, height := window.Size()
	areas, primary := a.compactWorkAreas()
	snapX, snapY := platform.SnapCompactWindowPosition(x, y, width, height, areas, primary)
	if snapX != x || snapY != y {
		window.SetPosition(snapX, snapY)
		x, y = snapX, snapY
	}

	next := domain.NormalizeCompactWindowBounds(domain.CompactWindowBounds{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Valid:  true,
	})

	a.mu.Lock()
	if a.compactBounds != next {
		a.compactBounds = next
	}
	a.mu.Unlock()
}

// OnCompactWindowResized keeps the remembered bounds in sync with the width
// chosen by dragging the compact window edge. The height remains driven by the
// compact layout whenever the visible service or environment counts change.
//
//wails:ignore
func (a *App) OnCompactWindowResized(event *application.WindowEvent) {
	window := a.compactWindow
	if window == nil {
		return
	}

	x, y := window.Position()
	width, height := window.Size()
	next := domain.NormalizeCompactWindowBounds(domain.CompactWindowBounds{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Valid:  true,
	})

	a.mu.Lock()
	if a.compactBounds != next {
		a.compactBounds = next
	}
	a.mu.Unlock()
}

// RefreshCompactWindowLayout recalculates the compact window height after the
// visible running-service or environment count changes.
func (a *App) RefreshCompactWindowLayout() {
	window := a.compactWindow
	if window == nil || !window.IsVisible() {
		return
	}
	a.applyCompactWindowBounds(a.ensureCompactWindowBounds())
}

// SetCompactViewCounts tells the compact window which target is currently
// displayed so its height follows that target's running services and
// environment groups rather than only the local machine counts.
func (a *App) SetCompactViewCounts(serviceCount, environmentGroupCount int) {
	if serviceCount < 0 {
		serviceCount = 0
	}
	if environmentGroupCount < 0 {
		environmentGroupCount = 0
	}
	a.mu.Lock()
	a.compactViewCountsOverride = true
	a.compactViewServiceCount = serviceCount
	a.compactViewEnvironmentGroupCount = environmentGroupCount
	a.mu.Unlock()
	a.RefreshCompactWindowLayout()
}

// PrepareCompactBounds computes and stores the initial compact window bounds.
//
//wails:ignore
func (a *App) PrepareCompactBounds() domain.CompactWindowBounds {
	return a.ensureCompactWindowBounds()
}

func isConfirmedRunningService(service domain.ManagedService) bool {
	if service.Status != "running" {
		return false
	}
	if service.StatusCheck == nil || service.StatusCheck.Result == domain.CheckResultError {
		return false
	}
	return true
}

func compactEnvironmentGroupCount(environments []domain.EnvironmentEntry) int {
	types := make(map[string]struct{}, len(environments))
	for _, environment := range environments {
		types[environment.Type] = struct{}{}
	}
	return len(types)
}

// BasicSettingsSnapshot returns the current basic settings without exposing the
// whole settings state. Used by main while creating windows.
//
//wails:ignore
func (a *App) BasicSettingsSnapshot() domain.BasicSettings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.basicSettings
}

func (a *App) refreshTrayMenu() {
	a.mu.RLock()
	mode := a.windowMode
	hidden := a.windowHidden
	showMain := a.trayShowMain
	showCompact := a.trayShowCompact
	a.mu.RUnlock()

	a.applyTrayText()

	if showMain == nil || showCompact == nil {
		return
	}

	showMain.SetEnabled(mode != domain.LaunchModeMain || hidden)
	// Keep this available even while compact mode is active: the floating
	// window may have been left behind on a disconnected monitor, and this item
	// must be able to bring it back into the current work area.
	showCompact.SetEnabled(true)
}

// applyTrayText keeps the tray tooltip and menu labels in the current language.
// Wails v3's MenuItem.SetLabel updates the native item in place (on Windows it
// calls SetMenuItemInfo through the item implementation), so the tray menu does
// not have to be rebuilt when the language changes.
func (a *App) applyTrayText() {
	a.mu.RLock()
	lang := a.lang
	tray := a.tray
	showMain := a.trayShowMain
	showCompact := a.trayShowCompact
	quitItem := a.trayQuit
	a.mu.RUnlock()

	setMenuItemLabel(showMain, i18n.T(lang, i18n.KeyTrayShowMain))
	setMenuItemLabel(showCompact, i18n.T(lang, i18n.KeyTrayShowCompact))
	setMenuItemLabel(quitItem, i18n.T(lang, i18n.KeyTrayQuit))

	if tray == nil {
		return
	}
	tooltip := i18n.T(lang, i18n.KeyTrayTooltip)
	a.mu.Lock()
	changed := a.trayTooltip != tooltip
	a.trayTooltip = tooltip
	a.mu.Unlock()
	if changed {
		tray.SetTooltip(tooltip)
	}
}

func setMenuItemLabel(item *application.MenuItem, label string) {
	if item == nil || item.Label() == label {
		return
	}
	item.SetLabel(label)
}

// currentLang returns the resolved interface language. It is read through the
// state lock because SaveBasicSettings can switch it while other goroutines are
// rendering notifications.
func (a *App) currentLang() i18n.Lang {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.lang
}

func (a *App) GetMainWindowPlacement() domain.WindowPlacement {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.mainWindowPlacement
}

func (a *App) GetCompactWindowBounds() domain.CompactWindowBounds {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.compactBounds
}

func (a *App) PersistCompactWindowBounds() {
	a.rememberCompactWindowBounds()
}

func (a *App) rememberMainWindowPlacement() {
	window := a.mainWindow
	if window == nil || window.IsMinimised() || window.IsMaximised() || window.IsFullscreen() {
		return
	}

	x, y := window.Position()

	a.mu.Lock()
	defer a.mu.Unlock()

	next := domain.WindowPlacement{X: x, Y: y, Valid: true}
	if a.mainWindowPlacement == next {
		return
	}
	a.mainWindowPlacement = next
	_ = a.saveLocked()
}

func (a *App) rememberCompactWindowBounds() {
	window := a.compactWindow
	if window == nil {
		return
	}

	x, y := window.Position()
	width, height := window.Size()
	next := domain.NormalizeCompactWindowBounds(domain.CompactWindowBounds{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Valid:  true,
	})

	a.mu.Lock()
	defer a.mu.Unlock()

	a.compactBounds = next
	_ = a.saveLocked()
}
