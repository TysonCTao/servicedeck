package main

import (
	"embed"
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

//go:embed build/windows/icon.ico
var appIcon []byte

const (
	wmDisplayChange = 0x007e
	wmSettingChange = 0x001a
	spiSetWorkArea  = 0x002f
)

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

	appService := appservice.New(compactBounds)
	notifier := notifications.New()

	wailsApp := application.New(application.Options{
		Name:        "ServiceDeck",
		Description: "本地服务台",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(notifier),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath:           appservice.WebviewDataDir(),
			DisableQuitOnLastWindowClosed: true,
			WndProcInterceptor: func(_ uintptr, msg uint32, wParam, _ uintptr) (uintptr, bool) {
				if msg == wmDisplayChange || (msg == wmSettingChange && wParam == spiSetWorkArea) {
					appService.ScheduleCompactWindowBoundsRecovery()
				}
				return 0, false
			},
		},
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
	mainWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            platform.InstanceName(),
		Width:            1280,
		Height:           860,
		MinWidth:         1200,
		MinHeight:        800,
		URL:              "/?window=main",
		Frameless:        true,
		InitialPosition:  application.WindowXY,
		X:                120,
		Y:                80,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Hidden:           startInCompact,
		Windows: application.WindowsWindow{
			// Acrylic supplies the real desktop blur; classic themes keep an
			// opaque CSS canvas on top of it, while the glass theme lets it show.
			BackdropType: application.Acrylic,
		},
	})
	compactWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:        "compact",
		Title:       platform.InstanceName() + " Compact",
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
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Hidden:           !startInCompact,
		Windows: application.WindowsWindow{
			BackdropType:            application.Acrylic,
			DisableIcon:             true,
			HiddenOnTaskbar:         true,
			WindowDidMoveDebounceMS: 60,
		},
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
