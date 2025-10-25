package main

import (
	"log"

	"github.com/getlantern/systray"
)

func (app *App) setupTray() {
	// Run tray in background and run webview in main thread
	go systray.Run(app.onTrayReady, app.onTrayExit)

	// Run webview on main thread (required for most platforms)
	app.runWebview()
}

func (app *App) onTrayReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("Beam")
	systray.SetTooltip("Beam Launcher - Läuft im Hintergrund")

	// Menu items - simplified since webview doesn't support hide/show
	mAbout := systray.AddMenuItem("Beam Launcher", "Version 1.0")
	mAbout.Disable() // Just informational
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Beenden", "Beam schließen")

	// Handle menu clicks
	go func() {
		for {
			select {
			case <-mQuit.ClickedCh:
				log.Println("Quitting from tray...")
				systray.Quit()

				// Close webview if it exists
				if app.webview != nil {
					app.webview.Terminate()
				}
				return
			}
		}
	}()
}

func (app *App) onTrayExit() {
	log.Println("Tray exiting...")
}
