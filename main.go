package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	cureapp "github.com/alexferl/cure/internal/app"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/trayicon.png
var trayIcon []byte

//go:embed build/trayiconTemplate.png
var trayIconTemplate []byte

//go:embed build/config.yml
var buildConfig []byte

func main() {
	cureapp.Version = buildVersion(buildConfig)
	// CURE_VERSION simulates running an older build so a real release shows
	// up as an update. See the README's "Testing the update flow".
	cureapp.OverrideVersion(os.Getenv("CURE_VERSION"))
	if handled, code := cureapp.RunCLI(os.Args[1:], os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}

	notifier := notifications.New()
	dockService := dock.New()
	dockUpdates := make(chan bool, 8)
	go runDockWorker(dockService, dockUpdates)
	updateStatus := &updateStatusWriter{}

	var window *application.WebviewWindow
	var tray *application.SystemTray
	appSvc := cureapp.New(notifier, func(settings cureapp.Settings) {
		visible := window != nil && window.IsVisible()
		applyUISettings(settings, window, tray, dockUpdates, visible)
	})

	app := application.New(application.Options{
		Name:        "Cure",
		Description: "A World of Warcraft addon manager",
		Services: []application.Service{
			application.NewService(notifier),
			application.NewService(appSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.alexferl.cure",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				handleSecondInstance(appSvc, window, dockUpdates, data)
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
	})

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Cure",
		Width:  1100,
		Height: 720,
		Hidden: hasArg(os.Args, "--hidden"),
		URL:    "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 40,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(18, 18, 24),
	})

	// Closing the window keeps Cure in the menu bar where the tray can reopen
	// it. Quitting from the tray exits the process. The Dock icon follows the
	// saved preference; by default it disappears with the window.
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		window.Hide()
		setDockVisible(dockUpdates, cureapp.LoadSettings().ShowDockIcon)
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(event *application.ApplicationEvent) {
		raw := event.Context().URL()
		if raw == "" {
			return
		}
		if err := appSvc.HandleDeepLink(raw); err != nil {
			log.Printf("Cure: %v", err)
		}
	})

	// Opening Cure again from Finder/Spotlight while it is menu-bar-only should
	// look like a normal launch: the window reappears with its Dock icon.
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		setDockVisible(dockUpdates, true)
	})

	tray = setupTray(app, appSvc, window, dockUpdates, updateStatus)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		applyUISettings(cureapp.LoadSettings(), window, tray, dockUpdates, !hasArg(os.Args, "--hidden"))
	})

	// Every release check, wherever it started, lands here so the menu bar
	// shows the update without opening the window.
	app.Event.On("cure:app-update", func(event *application.CustomEvent) {
		state, ok := event.Data.(cureapp.UpdateState)
		if !ok {
			return
		}
		updateStatus.record(state.UpdateAvailable)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// runDockWorker applies activation-policy changes off the main thread. The
// dock service dispatches to the Cocoa main queue, so calling it directly from
// a window hook (which runs on the main thread) would deadlock.
func runDockWorker(dockService *dock.DockService, updates <-chan bool) {
	for visible := range updates {
		if visible {
			dockService.ShowAppIcon()
		} else {
			dockService.HideAppIcon()
		}
	}
}

// setDockVisible queues one Dock-icon update without ever blocking a UI event.
func setDockVisible(updates chan<- bool, visible bool) {
	select {
	case updates <- visible:
	default:
	}
}

// applyUISettings applies menu-bar and Dock preferences. windowVisible keeps
// the Dock icon while the window is open even when the user chose to hide it
// after closing. The Dock only exists on macOS, so elsewhere the tray icon is
// the only way back and stays visible regardless of the preference.
func applyUISettings(settings cureapp.Settings, window *application.WebviewWindow, tray *application.SystemTray, dockUpdates chan<- bool, windowVisible bool) {
	if tray != nil {
		if settings.ShowMenuBarIcon || runtime.GOOS != "darwin" {
			tray.Show()
		} else {
			tray.Hide()
		}
	}
	showDock := settings.ShowDockIcon || windowVisible
	if window == nil {
		showDock = settings.ShowDockIcon
	}
	setDockVisible(dockUpdates, showDock)
}

// updateStatusWriter keeps the update state visible in the menu bar. A menu
// item label is the only no-window indicator every platform offers; a Dock
// badge is hidden exactly when the player chose to hide the Dock icon.
type updateStatusWriter struct {
	item      *application.MenuItem
	checked   bool
	available bool
}

// setMenuItem attaches the tray item the indicator renders into. Until the
// first check the item stays hidden so the menu never offers a dead action.
func (w *updateStatusWriter) setMenuItem(item *application.MenuItem) {
	w.item = item
	w.render()
}

// record remembers the last check and refreshes the tray label.
func (w *updateStatusWriter) record(available bool) {
	w.checked = true
	w.available = available
	w.render()
}

func (w *updateStatusWriter) render() {
	if w.item == nil {
		return
	}
	w.item.SetHidden(!w.checked)
	if w.available {
		w.item.SetLabel("Cure update available")
	} else {
		w.item.SetLabel("Cure is up to date")
	}
}

func hasArg(args []string, want string) bool {
	return slices.Contains(args[1:], want)
}

// setupTray builds the menu-bar menu. The cureUpdate item carries the update
// state in its label, so the player sees a new Cure release without opening
// the window.
func setupTray(app *application.App, appSvc *cureapp.App, window *application.WebviewWindow, dockUpdates chan<- bool, updateStatus *updateStatusWriter) *application.SystemTray {
	menu := application.NewMenu()
	menu.Add("Open Cure").SetAccelerator("CmdOrCtrl+N").OnClick(func(*application.Context) {
		showWindow(window, dockUpdates)
	})
	menu.AddSeparator()
	showCureUpdates := menu.Add("").SetHidden(true).OnClick(func(*application.Context) {
		showWindow(window, dockUpdates)
		app.Event.Emit("cure:open-settings")
	})
	updateStatus.setMenuItem(showCureUpdates)
	menu.Add("Check for updates").OnClick(func(*application.Context) {
		go func() {
			updates, err := appSvc.CheckUpdates()
			if err != nil {
				appSvc.Notify("Cure", "Update check failed: "+err.Error())
				return
			}
			count := 0
			for _, update := range updates {
				if update.Available {
					count++
				}
			}
			// Also look for a newer Cure itself, so the tray reports both
			// kinds of update in one place.
			appUpdate, appErr := appSvc.CheckAppUpdate()
			if appErr != nil {
				appSvc.Notify("Cure", "Cure update check failed: "+appErr.Error())
			}
			if count == 0 && !appUpdate.UpdateAvailable {
				appSvc.Notify("Cure", "Everything is up to date.")
				return
			}
			parts := make([]string, 0, 2)
			if count > 0 {
				parts = append(parts, fmt.Sprintf("%d addon update%s available.", count, cureapp.Plural(count)))
			}
			if appUpdate.UpdateAvailable {
				parts = append(parts, "Cure "+appUpdate.LatestVersion+" is available.")
			}
			appSvc.Notify("Cure", strings.Join(parts, " "))
		}()
	})
	menu.Add("Update all").OnClick(func(*application.Context) {
		go func() {
			result, err := appSvc.UpdateAllAddons()
			if err != nil {
				appSvc.Notify("Cure", "Update failed: "+err.Error())
				return
			}
			if len(result.Updated) == 0 && len(result.Failed) == 0 {
				appSvc.Notify("Cure", "Everything is up to date.")
				return
			}
			app.Event.Emit("cure:refresh")
		}()
	})
	menu.AddSeparator()
	menu.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
		app.Quit()
	})

	tray := app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayIconTemplate)
	} else {
		tray.SetIcon(trayIcon)
	}
	tray.SetTooltip("Cure")
	tray.SetMenu(menu)
	// Leave the click handler unset so macOS opens the menu with a normal
	// left click, the same as the right click. Reopening the window is the
	// menu's "Open Cure" item.
	return tray
}

func showWindow(window *application.WebviewWindow, dockUpdates chan<- bool) {
	if window == nil {
		return
	}
	if window.IsVisible() {
		window.Focus()
		return
	}
	// Keep the Dock icon while the window is open, then let the close hook
	// apply the saved preference again.
	setDockVisible(dockUpdates, true)
	window.Show()
	window.Focus()
}

func handleSecondInstance(appSvc *cureapp.App, window *application.WebviewWindow, dockUpdates chan<- bool, data application.SecondInstanceData) {
	for _, arg := range data.Args {
		arg = strings.TrimSpace(arg)
		if !strings.HasPrefix(strings.ToLower(arg), "cure://") {
			continue
		}
		if err := appSvc.HandleDeepLink(arg); err != nil {
			log.Printf("Cure: %v", err)
			continue
		}
		showWindow(window, dockUpdates)
	}
}

// buildVersion reads the application version from the embedded Wails build
// config, so build/config.yml remains the single source of truth.
func buildVersion(config []byte) string {
	inInfo := false
	for _, line := range strings.Split(string(config), "\n") {
		if line == "info:" {
			inInfo = true
			continue
		}
		if !inInfo {
			continue
		}
		if line == "" || line[0] != ' ' && line[0] != '\t' {
			break
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "version:") {
			version := strings.TrimSpace(strings.TrimPrefix(trimmed, "version:"))
			return strings.Trim(version, `"'`)
		}
	}
	return "dev"
}
