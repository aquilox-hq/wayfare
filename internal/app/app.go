// Package app builds the application: it makes the services, sets up the
// window and runs the app.
package app

import (
	"io/fs"
	"os"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"wayfare/internal/core/cookies"
	release "wayfare/internal/core/extensions"
	channels "wayfare/internal/core/updates"
	"wayfare/internal/services/agents"
	"wayfare/internal/services/bodies"
	"wayfare/internal/services/collections"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/extensions"
	"wayfare/internal/services/history"
	"wayfare/internal/services/requests"
	"wayfare/internal/services/runs"
	"wayfare/internal/services/session"
	"wayfare/internal/services/settings"
	"wayfare/internal/services/themes"
	"wayfare/internal/services/updates"
	agentfile "wayfare/internal/store/agents"
	"wayfare/internal/store/appfolders"
	"wayfare/internal/store/modified"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/typedsecrets"
)

// linuxID is the name the desktop file is installed under (build/linux), which is
// how a Linux desktop finds the window's name and icon. A Flatpak must have this
// same ID, as it may own no name on the bus that does not start with it. macOS and
// Windows keep the ID in build/config.yml, which Flathub would refuse: it ends in
// ".app".
const linuxID = "com.aquilox.wayfare"

// Run sets up the services and the window, and runs the app until it is closed.
// assets is the built frontend, which main embeds.
func Run(assets fs.FS) error {
	// To install an update, the app starts a second copy of itself, which swaps the
	// files and exits here. It comes first, as that copy needs nothing else.
	updater.HandleHelperMode()

	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	folders := appfolders.In(configDir)
	jars := &cookies.Jars{}
	sessionService := session.New(folders.Session)
	settingsService := settings.New(folders.Settings)
	historyService := history.New(folders.History)
	environmentService := environments.New(folders.Environments, folders.SecretsKey)
	bodyService := bodies.New()
	requestService := requests.New(jars, environmentService, bodyService, requests.EmitConsole)
	runService := runs.New(requestService, folders.Runs)
	secretsKey := secrets.Key{File: folders.SecretsKey}
	collectionService := collections.New(folders.Collections, typedsecrets.Store{File: folders.TypedSecrets, Key: secretsKey}, modified.Store{File: folders.Modified, Collections: folders.Collections}, jars, historyService, runService, environmentService)

	current, err := release.Current()
	if err != nil {
		return err
	}
	extensionService, err := extensions.New(folders.Extensions, current)
	if err != nil {
		return err
	}
	themeService := themes.New(folders.Themes, current.Tag)
	agentService := agents.New(agents.Services{
		Collections: collectionService, Environments: environmentService, Requests: requestService, Runs: runService,
		History: historyService, Bodies: bodyService, Settings: settingsService,
	}, agentfile.SetupStore{File: folders.Agents, Lock: secretsKey}, agentfile.ChangesIn(folders), current.Tag)

	updateService := updates.New(current.Tag, func() bool {
		saved, _ := settingsService.Load() // It gives the defaults with an error.
		return saved.CheckForUpdates
	}, func() channels.Channel {
		saved, _ := settingsService.Load()
		return saved.UpdateChannel
	})

	// set once the window is made; a second copy may start before that
	var showWindow atomic.Pointer[func()]
	// Two copies would write over each other's files. A second one shows the window of
	// the first, and exits.
	var singleInstance *application.SingleInstanceOptions
	if canFindOtherCopy() {
		singleInstance = &application.SingleInstanceOptions{
			UniqueID: linuxID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if show := showWindow.Load(); show != nil {
					(*show)()
				}
			},
		}
	}
	app := application.New(application.Options{
		Name:        "Wayfare",
		Description: "Desktop API client",
		Services: []application.Service{
			application.NewService(settingsService),
			application.NewService(sessionService),
			application.NewService(requestService),
			application.NewService(runService),
			application.NewService(environmentService),
			application.NewService(collectionService),
			application.NewService(historyService),
			application.NewService(extensionService),
			application.NewService(themeService),
			application.NewService(updateService),
			application.NewService(agentService),
			// a picture or a PDF is drawn from its file, at bodies.Route
			application.NewServiceWithOptions(bodyService, application.ServiceOptions{Route: bodies.Route}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: singleInstance,
		ShouldQuit:     sessionService.MayQuit,
		Linux: application.LinuxOptions{
			ApplicationID: linuxID,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Not before this, as a second copy of the app has exited by now, and so does not
	// take the port.
	agentService.Start()

	// This is the menu macOS would give, without its File menu. That menu holds
	// only Close, which would take ⌘W from the tabs and close the window
	// instead.
	if runtime.GOOS == "darwin" {
		menu := application.NewMenu()
		menu.AddRole(application.AppMenu)
		menu.AddRole(application.EditMenu)
		menu.AddRole(application.ViewMenu)
		menu.AddRole(application.WindowMenu)
		menu.AddRole(application.HelpMenu)
		app.Menu.SetApplicationMenu(menu)
	}

	// The compact toolbar keeps the window buttons roughly centred in the 37px top bar.
	titleBar := application.MacTitleBarHiddenInset
	titleBar.ToolbarStyle = application.MacToolbarStyleUnifiedCompact

	// On other systems there is no frame: the top bar is the title bar, and it
	// draws the window's buttons. On Linux, this also gives the edges that
	// resize the window.
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Wayfare",
		Frameless: runtime.GOOS != "darwin",
		Width:     1280,
		Height:    800,
		MinWidth:  960,
		MinHeight: 600,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 37,
			TitleBar:                titleBar,
		},
		BackgroundColour: application.NewRGB(19, 18, 17),
		URL:              "/",
	})

	// Closing the window quits the app, but only once the window is gone: too late
	// to ask, so it is asked here as well as in ShouldQuit.
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !sessionService.MayQuit() {
			event.Cancel()
		}
	})
	show := func() {
		window.UnMinimise()
		window.Show()
		window.Focus()
	}
	showWindow.Store(&show)

	return app.Run()
}
