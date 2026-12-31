package main

import (
	"embed"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	appservice "servicedeck/internal/app"
	"servicedeck/internal/domain"
	"servicedeck/internal/platform"
)

//go:embed all:frontend/dist
var assets embed.FS

// noStoreMiddleware keeps every asset out of the WebView cache. A cached
// index.html kept serving the previous bundle after a rebuild, which made UI
// fixes look like they had no effect; the whole app is served from embedded
// bytes, so caching buys nothing and only creates confusion.
func noStoreMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// windowTitle adds a Beta marker to the window title so a pre-release build is
// recognisable next to an installed stable one.
func windowTitle() string {
	title := platform.InstanceName()
	if strings.Contains(strings.ToLower(domain.AppVersion), "-beta") {
		title += " Beta"
	}
	return title
}

func main() {
	launchMode, compactBounds := parseLaunchArgs(os.Args[1:])
	if err := platform.EnsureRunAsAdministrator(os.Args[1:]); err != nil {
		println("Elevation warning:", err.Error())
	}

	// Acquire after elevation: a non-elevated process that hands over to an
	// elevated child and exits must not hold the mutex while doing so, or the
	// child would see "already running" and quit too.
	if platform.AcquireSingleInstance("Local\\" + platform.InstanceName() + ".SingleInstance") {
		platform.FocusExistingWindow()
		return
	}
	defer platform.ReleaseSingleInstance()

	// On platforms without a named mutex the lock lives in the data directory,
	// which also keeps two instances from writing the same state file. Windows
	// resolves the data root the same way it did before; the lock call is a
	// no-op there.
	if platform.AcquireInstanceLock(appservice.PrepareDataDir()) {
		platform.FocusExistingWindow()
		return
	}
	defer platform.ReleaseInstanceLock()

	appService := appservice.New(compactBounds)
	notifier := notifications.New()

	wailsApp := application.New(application.Options{
		Name:        "ServiceDeck",
		Description: "本地服务台",
		Icon:        platform.PrepareAppIcon(appIcon),
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(notifier),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: noStoreMiddleware,
		},
		Windows: windowsAppOptions(appService),
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})
	appService.AttachApplication(wailsApp)
	appService.AttachNotifications(notifier)

	startInCompact := launchMode == domain.LaunchModeCompact || appService.BasicSettingsSnapshot().LaunchCompactOnStartup
	compactBounds = appService.PrepareCompactBounds()
	backgroundType, backgroundColour := windowBackground()
	mainWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            windowTitle(),
		Width:            1280,
		Height:           860,
		MinWidth:         1200,
		MinHeight:        800,
		URL:              "/?window=main",
		Frameless:        mainWindowFrameless(),
		InitialPosition:  application.WindowXY,
		X:                120,
		Y:                80,
		BackgroundType:   backgroundType,
		BackgroundColour: backgroundColour,
		Hidden:           startInCompact,
		Windows:          mainWindowChrome(),
		Mac:              macMainWindowChrome(),
	})
	compactWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:        "compact",
		Title:       windowTitle() + " Compact",
		Width:       compactBounds.Width,
		Height:      compactBounds.Height,
		MinWidth:    domain.CompactMinWidth,
		MaxWidth:    domain.CompactMaxWidth,
		MinHeight:   domain.CompactMinHeight,
		URL:         "/?window=compact",
		Frameless:   true,
		AlwaysOnTop: false,
		// Width is resized only through the overlay's custom edge handles so the
		// height can stay content-driven; native edge resizing would also
		// change the height.
		DisableResize: true,
		// The compact overlay renders its own caption controls; hide the native
		// frameless close glyph.
		CloseButtonState: application.ButtonHidden,
		InitialPosition:  application.WindowXY,
		X:                compactBounds.X,
		Y:                compactBounds.Y,
		BackgroundType:   backgroundType,
		BackgroundColour: backgroundColour,
		Hidden:           !startInCompact,
		Windows:          compactWindowChrome(),
		Mac:              macCompactWindowChrome(),
	})

	appService.AttachWindows(mainWindow, compactWindow)
	appService.SetWindowMode(startInCompact)
	mainWindow.RegisterHook(events.Common.WindowClosing, appService.OnMainWindowClosing)
	compactWindow.RegisterHook(events.Common.WindowClosing, appService.OnCompactWindowClosing)
	compactWindow.RegisterHook(events.Common.WindowDidMove, appService.OnCompactWindowMoved)
	compactWindow.RegisterHook(events.Common.WindowDidResize, appService.OnCompactWindowResized)
	refreshThemeIcons := func(_ *application.WindowEvent) { appService.ApplyThemeIcons() }
	mainWindow.RegisterHook(events.Common.WindowRuntimeReady, refreshThemeIcons)
	compactWindow.RegisterHook(events.Common.WindowRuntimeReady, refreshThemeIcons)
	appService.SetupTray(appIcon)
	appService.StartUpdateChecker()

	if err := wailsApp.Run(); err != nil {
		println("Error:", err.Error())
	}
}

func parseLaunchArgs(args []string) (string, domain.CompactWindowBounds) {
	launchMode := domain.LaunchModeMain
	bounds := domain.CompactWindowBounds{}

	for _, rawArg := range args {
		arg := strings.TrimSpace(rawArg)
		switch {
		case strings.EqualFold(arg, "--compact-window"):
			launchMode = domain.LaunchModeCompact
		case strings.HasPrefix(strings.ToLower(arg), "--compact-x="):
			if value, err := strconv.Atoi(strings.TrimSpace(arg[len("--compact-x="):])); err == nil {
				bounds.X = value
				bounds.Valid = true
			}
		case strings.HasPrefix(strings.ToLower(arg), "--compact-y="):
			if value, err := strconv.Atoi(strings.TrimSpace(arg[len("--compact-y="):])); err == nil {
				bounds.Y = value
				bounds.Valid = true
			}
		case strings.HasPrefix(strings.ToLower(arg), "--compact-w="):
			if value, err := strconv.Atoi(strings.TrimSpace(arg[len("--compact-w="):])); err == nil {
				bounds.Width = value
			}
		case strings.HasPrefix(strings.ToLower(arg), "--compact-h="):
			if value, err := strconv.Atoi(strings.TrimSpace(arg[len("--compact-h="):])); err == nil {
				bounds.Height = value
			}
		}
	}

	return launchMode, bounds
}
