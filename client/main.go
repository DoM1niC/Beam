package main

import (
	"beam/client/api"
	"beam/client/config"
	"beam/client/library"
	"beam/shared"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	webview "github.com/webview/webview_go"
)

//go:embed ui/*
var uiFiles embed.FS

type App struct {
	api            *api.Client
	webview        webview.WebView
	downloads      map[string]chan *shared.DownloadProgress
	downloadStatus map[string]*shared.DownloadProgress // Latest progress for each download
	downloadsMutex sync.RWMutex                        // Protect downloads and downloadStatus maps
	config         *config.Config
	configPath     string
	isVisible      bool
}

// Simple icon data (16x16 PNG encoded as base64, decoded to bytes)
var iconData = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x10,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0xF3, 0xFF, 0x61, 0x00, 0x00, 0x00,
	0x4F, 0x49, 0x44, 0x41, 0x54, 0x38, 0x8D, 0x63, 0xFC, 0xFF, 0xFF, 0x3F,
	0x03, 0x25, 0x80, 0x89, 0x81, 0x42, 0x48, 0x8C, 0x52, 0x1C, 0x5C, 0x5C,
	0x5C, 0x28, 0x15, 0x14, 0x94, 0xE2, 0xE0, 0xE2, 0x42, 0xA9, 0xA0, 0xA0,
	0x14, 0x07, 0x97, 0x17, 0x4A, 0x05, 0x05, 0xA5, 0x38, 0xB8, 0xBC, 0x50,
	0x2A, 0x28, 0x28, 0xC5, 0xC1, 0xE5, 0x85, 0x52, 0x41, 0x41, 0x29, 0x0E,
	0xAE, 0x2E, 0x94, 0x0A, 0x0A, 0x4A, 0x71, 0x70, 0x79, 0xA1, 0x54, 0x50,
	0x50, 0x00, 0x00, 0x7C, 0x8F, 0x37, 0xDE, 0xCB, 0x8E, 0x2F, 0x29, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
}

var globalApp *App

func main() {
	log.Println("Starting Beam Client...")

	// Check for single instance
	if err := CheckSingleInstance(); err != nil {
		log.Fatal(err)
	}
	defer ReleaseLock()

	// Try to load config.json from current directory first
	configPath := "./config.json"

	// If not found, try home directory
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("Failed to get home directory:", err)
		}
		configDir := filepath.Join(homeDir, ".beam")
		configPath = filepath.Join(configDir, "config.json")
	}

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	log.Println("Server URL:", cfg.ServerURL)
	log.Println("Install Path:", cfg.InstallPath)

	// Initialize library
	lib, err := library.New(cfg.InstallPath)
	if err != nil {
		log.Fatal("Failed to initialize library:", err)
	}

	// Initialize API client
	apiClient := api.New(cfg, lib)

	// Create app instance
	globalApp = &App{
		api:            apiClient,
		downloads:      make(map[string]chan *shared.DownloadProgress),
		downloadStatus: make(map[string]*shared.DownloadProgress),
		config:         cfg,
		configPath:     configPath,
		isVisible:      true,
	}

	// Start system tray
	globalApp.setupTray()
}

func (app *App) runWebview() {
	// Create webview
	debug := true
	w := webview.New(debug)
	defer w.Destroy()

	app.webview = w

	w.SetTitle("Beam Launcher")
	w.SetSize(1280, 800, webview.HintNone)

	// Bind API functions to JavaScript
	app.bindFunctions()

	// Read HTML content
	htmlContent, err := uiFiles.ReadFile("ui/index.html")
	if err != nil {
		log.Fatal("Failed to read HTML:", err)
	}

	// Read JS
	jsContent, err := uiFiles.ReadFile("ui/client.js")
	if err != nil {
		log.Fatal("Failed to read JS:", err)
	}

	// Inject server URL and combine HTML with timestamp to force cache refresh
	timestamp := time.Now().UnixNano()
	fullHTML := string(htmlContent)

	// Add cache-busting comment to force reload
	fullHTML += fmt.Sprintf(`<!-- CACHE_BUST_%d -->`, timestamp)

	fullHTML += fmt.Sprintf(`
		<script>
			window.serverURL = '%s';
			window.__CACHE_BUST__ = %d;
			console.log('=== CLIENT.JS VERSION 2.0 LOADED AT:', new Date().toISOString(), 'CACHE_BUST:', %d, '===');
			console.log('=== THIS IS THE NEW VERSION WITH DEBUG LOGS ===');
			%s
		</script>
	`, app.config.ServerURL, timestamp, timestamp, string(jsContent))

	// Encode HTML as base64 for data URL
	encoded := base64.StdEncoding.EncodeToString([]byte(fullHTML))
	dataURL := "data:text/html;base64," + encoded

	// Navigate to the data URL
	w.Navigate(dataURL)

	// Test if eval works after a short delay
	go func() {
		time.Sleep(2 * time.Second)
		log.Println("Testing JavaScript eval...")
		w.Eval("console.log('=== EVAL TEST FROM GO ==='); if (typeof window.onDownloadProgress === 'function') { console.log('onDownloadProgress IS DEFINED'); } else { console.error('onDownloadProgress NOT DEFINED!'); }")
	}()

	// Run
	log.Println("Beam Client started successfully!")
	w.Run()
}

// Bind Go functions to JavaScript
func (app *App) bindFunctions() {
	// Get apps from store
	app.webview.Bind("getApps", func(paramsJSON string) string {
		var params map[string]interface{}
		json.Unmarshal([]byte(paramsJSON), &params)

		apps, err := app.api.GetApps(params)
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(apps)
	})

	// Get app details
	app.webview.Bind("getAppDetails", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		appDetails, err := app.api.GetAppDetails(params["id"])
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(appDetails)
	})

	// Get library
	app.webview.Bind("getLibrary", func(paramsJSON string) string {
		apps, err := app.api.GetLibrary()
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(apps)
	})

	// Install app
	app.webview.Bind("install", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		appID := params["id"]

		// Check if already downloading (with mutex protection)
		app.downloadsMutex.Lock()
		if _, exists := app.downloads[appID]; exists {
			app.downloadsMutex.Unlock()
			log.Printf("Download already in progress for %s, ignoring duplicate request", appID)
			return app.errorResponse(fmt.Errorf("download already in progress"))
		}

		progressChan := make(chan *shared.DownloadProgress, 100)
		app.downloads[appID] = progressChan
		app.downloadsMutex.Unlock()

		// Start installation in background
		go func(id string, ch chan<- *shared.DownloadProgress) {
			defer func() {
				close(ch)
				app.downloadsMutex.Lock()
				delete(app.downloads, id)
				app.downloadsMutex.Unlock()
				log.Printf("Installation goroutine ended for %s", id)
			}()

			err := app.api.Install(id, ch)
			if err != nil {
				log.Printf("Installation failed for %s: %v", id, err)
				// Send error status before closing
				select {
				case ch <- &shared.DownloadProgress{
					AppID:      id,
					Status:     "failed",
					Percentage: 0,
					Error:      err.Error(),
				}:
				default:
					// Channel might be full or blocked, skip
					log.Printf("Could not send error status for %s", id)
				}
			}
		}(appID, progressChan)

		// Monitor progress
		go app.monitorProgress(appID, progressChan)

		return app.successResponse(map[string]string{"status": "started"})
	})

	// Update app
	app.webview.Bind("update", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		appID := params["id"]

		app.downloadsMutex.Lock()
		progressChan := make(chan *shared.DownloadProgress, 100)
		app.downloads[appID] = progressChan
		app.downloadsMutex.Unlock()

		go func() {
			err := app.api.Update(appID, progressChan)
			if err != nil {
				log.Printf("Update failed for %s: %v", appID, err)
				// Send error status before closing
				progressChan <- &shared.DownloadProgress{
					AppID:      appID,
					Status:     "failed",
					Percentage: 0,
					Error:      err.Error(),
				}
			}
			close(progressChan)
			app.downloadsMutex.Lock()
			delete(app.downloads, appID)
			app.downloadsMutex.Unlock()
		}()

		go app.monitorProgress(appID, progressChan)

		return app.successResponse(map[string]string{"status": "started"})
	})

	// Verify app
	app.webview.Bind("verify", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		appID := params["id"]

		app.downloadsMutex.Lock()
		progressChan := make(chan *shared.DownloadProgress, 100)
		app.downloads[appID] = progressChan
		app.downloadsMutex.Unlock()

		go func() {
			result, err := app.api.Verify(appID, progressChan)
			if err != nil {
				log.Printf("Verification failed for %s: %v", appID, err)
			} else {
				log.Printf("Verification result: %+v", result)
			}
			close(progressChan)
			app.downloadsMutex.Lock()
			delete(app.downloads, appID)
			app.downloadsMutex.Unlock()
		}()

		go app.monitorProgress(appID, progressChan)

		return app.successResponse(map[string]string{"status": "started"})
	})

	// Launch app
	app.webview.Bind("launch", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		err := app.api.Launch(params["id"])
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(map[string]string{"status": "launched"})
	})

	// Launch app with parameters
	app.webview.Bind("launchWithParams", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		err := app.api.LaunchWithParams(params["id"], params["params"])
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(map[string]string{"status": "launched"})
	})

	// Uninstall app
	app.webview.Bind("uninstall", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		err := app.api.Uninstall(params["id"])
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(map[string]string{"status": "uninstalled"})
	})

	// Create shortcut
	app.webview.Bind("createShortcut", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		err := app.api.CreateShortcut(params["id"])
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(map[string]string{"status": "created"})
	})

	// Check for updates (all apps)
	app.webview.Bind("checkUpdates", func(paramsJSON string) string {
		updates, err := app.api.CheckUpdates()
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(updates)
	})

	// Check for update (single app)
	app.webview.Bind("checkUpdate", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		appID := params["id"]
		updateInfo, err := app.api.CheckSingleUpdate(appID)
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(updateInfo)
	})

	// Get config
	app.webview.Bind("getConfig", func(paramsJSON string) string {
		log.Println("getConfig called")
		return app.successResponse(app.config)
	})

	// Get download progress - for polling
	app.webview.Bind("getDownloadProgress", func(paramsJSON string) string {
		// Return all current download statuses (with mutex protection)
		app.downloadsMutex.RLock()
		var allProgress []*shared.DownloadProgress
		for _, progress := range app.downloadStatus {
			allProgress = append(allProgress, progress)
		}
		app.downloadsMutex.RUnlock()
		return app.successResponse(allProgress)
	})

	// Set bandwidth limit
	log.Println("Binding setBandwidthLimit function...")
	app.webview.Bind("setBandwidthLimit", func(paramsJSON string) string {
		log.Printf("!!! setBandwidthLimit CALLED with: %s", paramsJSON)

		var params map[string]interface{}
		if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
			log.Printf("Failed to unmarshal params: %v", err)
			return app.errorResponse(fmt.Errorf("invalid parameters: %w", err))
		}

		log.Printf("Parsed params: %+v", params)

		limitVal, ok := params["limit"]
		if !ok {
			log.Println("Limit parameter missing")
			return app.errorResponse(fmt.Errorf("limit parameter missing"))
		}

		var limit int64
		switch v := limitVal.(type) {
		case float64:
			limit = int64(v)
			log.Printf("Limit as float64: %f -> %d", v, limit)
		case int:
			limit = int64(v)
			log.Printf("Limit as int: %d", limit)
		case int64:
			limit = v
			log.Printf("Limit as int64: %d", limit)
		default:
			log.Printf("Invalid limit type: %T", v)
			return app.errorResponse(fmt.Errorf("invalid limit type: %T", v))
		}

		log.Printf("Setting bandwidth limit to: %d bytes/s", limit)
		app.config.BandwidthLimit = limit

		// Save config
		log.Printf("Saving config to: %s", app.configPath)
		err := config.Save(app.configPath, app.config)
		if err != nil {
			log.Printf("Failed to save config: %v", err)
			return app.errorResponse(err)
		}
		log.Println("Config saved successfully")

		// Update sync engine bandwidth limit
		app.api.SetBandwidthLimit(limit)
		log.Println("Sync engine updated")

		result := app.successResponse(map[string]string{"status": "updated"})
		log.Printf("Returning success response: %s", result)
		return result
	})

	// Set language
	app.webview.Bind("setLanguage", func(paramsJSON string) string {
		var params map[string]string
		json.Unmarshal([]byte(paramsJSON), &params)

		language := params["language"]
		if language != "de" && language != "en" {
			return app.errorResponse(fmt.Errorf("invalid language: %s", language))
		}

		app.config.Language = language

		// Save config
		err := config.Save(app.configPath, app.config)
		if err != nil {
			return app.errorResponse(err)
		}

		return app.successResponse(map[string]string{"status": "updated"})
	})

	// Cancel download
	app.webview.Bind("cancelDownload", func(paramsJSON string) string {
		log.Printf("!!! cancelDownload binding called with: %s", paramsJSON)

		var params map[string]string
		if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
			log.Printf("!!! Failed to unmarshal params: %v", err)
			return app.errorResponse(fmt.Errorf("invalid parameters"))
		}

		appID := params["id"]
		log.Printf("!!! Cancelling download for: %s", appID)

		// IMMEDIATELY remove from UI maps - don't wait for anything! (with mutex)
		app.downloadsMutex.Lock()
		delete(app.downloadStatus, appID)
		delete(app.downloads, appID)
		app.downloadsMutex.Unlock()

		// Do ALL the heavy work in a background goroutine - DON'T BLOCK!
		go func(id string) {
			log.Printf("!!! Background: Starting cancel for: %s", id)

			// Cancel the download (close TCP connections)
			if err := app.api.CancelDownload(id); err != nil {
				log.Printf("!!! Background: CancelDownload failed: %v", err)
			} else {
				log.Printf("!!! Background: CancelDownload succeeded for: %s", id)
			}

			// Delete the app folder
			log.Printf("!!! Background: Starting Uninstall for: %s", id)
			app.api.Uninstall(id)
			log.Printf("!!! Background: Uninstall completed for: %s", id)
		}(appID)

		// Return IMMEDIATELY to unblock the webview
		log.Printf("!!! Returning success response IMMEDIATELY for: %s", appID)
		return app.successResponse(map[string]string{"status": "cancelled"})
	})

	// Pause download
	app.webview.Bind("pauseDownload", func(paramsJSON string) string {
		log.Printf("!!! pauseDownload binding called with: %s", paramsJSON)

		var params map[string]string
		if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
			log.Printf("!!! Failed to unmarshal params: %v", err)
			return app.errorResponse(fmt.Errorf("invalid parameters"))
		}

		appID := params["id"]
		log.Printf("!!! Pausing download for: %s", appID)

		// Update status to paused in UI (with mutex protection)
		app.downloadsMutex.Lock()
		if status, exists := app.downloadStatus[appID]; exists {
			status.Status = "paused"
		}
		app.downloadsMutex.Unlock()

		// Pause in background - DON'T delete app or uninstall!
		go func(id string) {
			log.Printf("!!! Background: Starting pause for: %s", id)
			if err := app.api.PauseDownload(id); err != nil {
				log.Printf("!!! Background: PauseDownload failed: %v", err)
			} else {
				log.Printf("!!! Background: PauseDownload succeeded for: %s", id)
			}
		}(appID)

		// Return IMMEDIATELY
		log.Printf("!!! Returning success response for pause: %s", appID)
		return app.successResponse(map[string]string{"status": "paused"})
	})

	// Resume download
	app.webview.Bind("resumeDownload", func(paramsJSON string) string {
		var params map[string]string
		if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
			return app.errorResponse(fmt.Errorf("invalid parameters"))
		}

		appID := params["id"]
		log.Printf("Resuming download for: %s", appID)

		// Clear pause flag in background
		go func(id string) {
			if err := app.api.ResumeDownload(id); err != nil {
				log.Printf("Failed to clear pause flag: %v", err)
			}
		}(appID)

		// Check if this was an update or new install (with mutex protection)
		app.downloadsMutex.Lock()
		isUpdate := false
		if status, exists := app.downloadStatus[appID]; exists {
			isUpdate = status.IsUpdate
		}

		// Remove from maps
		delete(app.downloadStatus, appID)
		delete(app.downloads, appID)

		// Start download based on type
		progressChan := make(chan *shared.DownloadProgress, 100)
		app.downloads[appID] = progressChan
		app.downloadsMutex.Unlock()

		if isUpdate {
			log.Printf("Restarting update download for: %s", appID)
			go func(id string, ch chan<- *shared.DownloadProgress) {
				defer func() {
					close(ch)
					delete(app.downloads, id)
				}()

				err := app.api.Update(id, ch)
				if err != nil {
					log.Printf("Resume update failed for %s: %v", id, err)
				}
			}(appID, progressChan)
		} else {
			log.Printf("Restarting install download for: %s", appID)
			go func(id string, ch chan<- *shared.DownloadProgress) {
				defer func() {
					close(ch)
					delete(app.downloads, id)
				}()

				err := app.api.Install(id, ch)
				if err != nil {
					log.Printf("Resume install failed for %s: %v", id, err)
				}
			}(appID, progressChan)
		}

		go app.monitorProgress(appID, progressChan)

		return app.successResponse(map[string]string{"status": "resumed"})
	})
}

// Monitor download progress and send to UI
func (app *App) monitorProgress(appID string, progressChan <-chan *shared.DownloadProgress) {
	log.Printf("Starting progress monitor for app: %s", appID)

	defer func() {
		log.Printf("Progress monitor ended for app: %s", appID)
	}()

	for progress := range progressChan {
		log.Printf("Progress update for %s: %.1f%% - %s (status: %s)", appID, progress.Percentage, progress.CurrentFile, progress.Status)

		// Store the latest progress in the map (with mutex protection)
		app.downloadsMutex.Lock()
		app.downloadStatus[appID] = progress
		app.downloadsMutex.Unlock()

		// If completed or failed, remove from map after a delay
		if progress.Status == "completed" || progress.Percentage >= 100 {
			go func(id string) {
				time.Sleep(2 * time.Second)
				app.downloadsMutex.Lock()
				delete(app.downloadStatus, id)
				app.downloadsMutex.Unlock()
				log.Printf("Removed completed download from status: %s", id)
			}(appID)
		} else if progress.Status == "failed" {
			// Remove immediately on failure, don't wait
			app.downloadsMutex.Lock()
			delete(app.downloadStatus, appID)
			app.downloadsMutex.Unlock()
			log.Printf("Removed failed download from status: %s", appID)
		}
	}
}

// Helper functions for responses
func (app *App) successResponse(data interface{}) string {
	result := map[string]interface{}{
		"success": true,
		"data":    data,
	}
	jsonData, _ := json.Marshal(result)
	return string(jsonData)
}

func (app *App) errorResponse(err error) string {
	result := map[string]interface{}{
		"success": false,
		"error":   err.Error(),
	}
	jsonData, _ := json.Marshal(result)
	return string(jsonData)
}
