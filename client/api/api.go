package api

import (
	"beam/client/config"
	"beam/client/launcher"
	"beam/client/library"
	"beam/client/sync"
	"beam/shared"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	config   *config.Config
	library  *library.Library
	sync     *sync.Engine
	launcher *launcher.Launcher
	client   *http.Client
}

func New(cfg *config.Config, lib *library.Library) *Client {
	syncEngine := sync.New(cfg.ServerURL, lib)
	launcherInstance := launcher.New(lib)

	// Set bandwidth limit from config
	if cfg.BandwidthLimit > 0 {
		syncEngine.SetBandwidthLimit(cfg.BandwidthLimit)
	}

	return &Client{
		config:   cfg,
		library:  lib,
		sync:     syncEngine,
		launcher: launcherInstance,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// GetApps fetches apps from server
func (c *Client) GetApps(params map[string]interface{}) ([]*shared.App, error) {
	url := fmt.Sprintf("%s/api/apps", c.config.ServerURL)

	// Build query parameters
	if len(params) > 0 {
		url += "?"
		first := true
		for k, v := range params {
			if !first {
				url += "&"
			}
			url += fmt.Sprintf("%s=%v", k, v)
			first = false
		}
	}

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apps []*shared.App
	if err := json.NewDecoder(resp.Body).Decode(&apps); err != nil {
		return nil, err
	}

	return apps, nil
}

// GetAppDetails fetches detailed information about an app
func (c *Client) GetAppDetails(appID string) (*shared.App, error) {
	url := fmt.Sprintf("%s/api/apps/%s", c.config.ServerURL, appID)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var app shared.App
	if err := json.NewDecoder(resp.Body).Decode(&app); err != nil {
		return nil, err
	}

	return &app, nil
}

// GetLibrary returns all installed apps
func (c *Client) GetLibrary() ([]*shared.LocalManifest, error) {
	return c.library.GetInstalledApps()
}

// Install installs an app
func (c *Client) Install(appID string, progressChan chan<- *shared.DownloadProgress) error {
	return c.sync.Install(appID, progressChan)
}

// Update updates an installed app
func (c *Client) Update(appID string, progressChan chan<- *shared.DownloadProgress) error {
	return c.sync.Update(appID, progressChan)
}

// Verify verifies and repairs app files
func (c *Client) Verify(appID string, progressChan chan<- *shared.DownloadProgress) (*shared.ValidationResult, error) {
	return c.sync.Verify(appID, progressChan)
}

// Launch launches an installed app
func (c *Client) Launch(appID string) error {
	return c.launcher.Launch(appID)
}

// LaunchWithParams launches an installed app with custom parameters
func (c *Client) LaunchWithParams(appID, params string) error {
	return c.launcher.LaunchWithParams(appID, params)
}

// Uninstall uninstalls an app
func (c *Client) Uninstall(appID string) error {
	return c.library.Uninstall(appID)
}

// CreateShortcut creates a desktop shortcut
func (c *Client) CreateShortcut(appID string) error {
	return c.launcher.CreateShortcut(appID)
}

// CheckUpdates checks for updates for all installed apps
func (c *Client) CheckUpdates() ([]*shared.UpdateInfo, error) {
	installed, err := c.library.GetInstalledApps()
	if err != nil {
		return nil, err
	}

	var updates []*shared.UpdateInfo

	for _, app := range installed {
		updateInfo, err := c.sync.CheckForUpdates(app.AppID)
		if err != nil {
			continue
		}

		if updateInfo != nil {
			updates = append(updates, updateInfo)
		}
	}

	return updates, nil
}

// CheckSingleUpdate checks for updates for a single app
func (c *Client) CheckSingleUpdate(appID string) (*shared.UpdateInfo, error) {
	return c.sync.CheckForUpdates(appID)
}

// GetServerURL returns the configured server URL
func (c *Client) GetServerURL() string {
	return c.config.ServerURL
}

// SetBandwidthLimit sets the download bandwidth limit
func (c *Client) SetBandwidthLimit(limit int64) {
	c.sync.SetBandwidthLimit(limit)
}

// CancelDownload cancels an ongoing download
func (c *Client) CancelDownload(appID string) error {
	// Cancel in sync engine
	err := c.sync.CancelDownload(appID)
	if err != nil {
		return err
	}

	// Clean up partially downloaded files
	return c.library.Uninstall(appID)
}

// PauseDownload pauses an ongoing download
func (c *Client) PauseDownload(appID string) error {
	return c.sync.PauseDownload(appID)
}

// ResumeDownload resumes a paused download
func (c *Client) ResumeDownload(appID string) error {
	return c.sync.ResumeDownload(appID)
}
