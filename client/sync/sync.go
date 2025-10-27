package sync

import (
	"beam/client/library"
	"beam/shared"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cavaliergopher/grab/v3"
	"golang.org/x/time/rate"
)

type Engine struct {
	serverURL      string
	library        *library.Library
	client         *http.Client
	grabClient     *grab.Client
	bandwidthLimit int64                         // bytes per second, 0 = unlimited
	rateLimiter    *rate.Limiter                 // global rate limiter for all downloads
	cancelFuncs    map[string]context.CancelFunc // cancel functions for downloads
	activeReqs     map[string]*grab.Response     // active grab requests per appID
	pausedDownloads map[string]bool              // track which downloads are paused
	reqMutex       sync.Mutex                    // protect activeReqs map
}

func New(serverURL string, lib *library.Library) *Engine {
	engine := &Engine{
		serverURL:       serverURL,
		library:         lib,
		client:          &http.Client{},
		grabClient:      grab.NewClient(),
		cancelFuncs:     make(map[string]context.CancelFunc),
		activeReqs:      make(map[string]*grab.Response),
		pausedDownloads: make(map[string]bool),
	}

	return engine
}

// SetBandwidthLimit sets download speed limit in bytes per second
func (e *Engine) SetBandwidthLimit(bytesPerSecond int64) {
	e.bandwidthLimit = bytesPerSecond

	// Create or update global rate limiter using token bucket
	if bytesPerSecond > 0 {
		// rate.Limit is bytes per second, burst allows short bursts
		e.rateLimiter = rate.NewLimiter(rate.Limit(bytesPerSecond), int(bytesPerSecond))
		fmt.Printf("!!! Bandwidth limit set to %d bytes/s\n", bytesPerSecond)
	} else {
		e.rateLimiter = nil
		fmt.Printf("!!! Bandwidth limit disabled (unlimited)\n")
	}
}

// CheckForUpdates checks if an update is available for an app
func (e *Engine) CheckForUpdates(appID string) (*shared.UpdateInfo, error) {
	// Get local manifest
	localManifest, err := e.library.LoadManifest(appID)
	if err != nil {
		return nil, err
	}

	// Get server manifest
	serverManifest, err := e.fetchManifest(appID)
	if err != nil {
		return nil, err
	}

	// Compare versions
	if localManifest.Version == serverManifest.Version {
		return nil, nil // No update needed
	}

	// Calculate files to update
	filesToUpdate := []string{}
	var updateSize int64

	// Create map of local files for quick lookup
	localFiles := make(map[string]shared.FileInfo)
	for _, f := range localManifest.Files {
		localFiles[f.Path] = f
	}

	// Check each server file
	for _, serverFile := range serverManifest.Files {
		localFile, exists := localFiles[serverFile.Path]

		// Download if file doesn't exist or hash is different
		if !exists || localFile.Hash != serverFile.Hash {
			filesToUpdate = append(filesToUpdate, serverFile.Path)
			updateSize += serverFile.Size
		}
	}

	return &shared.UpdateInfo{
		AppID:          appID,
		CurrentVersion: localManifest.Version,
		LatestVersion:  serverManifest.Version,
		UpdateSize:     updateSize,
		FilesToUpdate:  filesToUpdate,
	}, nil
}

// Install downloads and installs an app
func (e *Engine) Install(appID string, progressChan chan<- *shared.DownloadProgress) error {
	// Create cancellable context
	ctx, cancel := context.WithCancel(context.Background())
	e.cancelFuncs[appID] = cancel
	defer func() {
		delete(e.cancelFuncs, appID)
	}()

	// Fetch app metadata
	app, err := e.fetchApp(appID)
	if err != nil {
		return err
	}

	// Fetch file manifest
	serverManifest, err := e.fetchManifest(appID)
	if err != nil {
		return err
	}

	// Download all files (DON'T create manifest yet!)
	progress := &shared.DownloadProgress{
		AppID:      appID,
		AppName:    app.Name,
		TotalFiles: len(serverManifest.Files),
		TotalBytes: serverManifest.TotalSize,
		Status:     "downloading",
		IsUpdate:   false,
		Cancelable: true,
	}

	var downloadedFiles []shared.FileInfo
	startTime := time.Now()

	for i, file := range serverManifest.Files {
		// Check if context was cancelled
		select {
		case <-ctx.Done():
			return fmt.Errorf("download cancelled by user")
		default:
		}

		progress.CurrentFile = file.Path
		progress.CompletedFiles = i
		progress.Status = "downloading"

		// Non-blocking send to progress channel
		if progressChan != nil {
			select {
			case progressChan <- progress:
				// Sent successfully
			default:
				// Channel full or closed, skip this update
				log.Printf("Progress channel blocked/closed for %s, skipping update", appID)
			}
		}

		// Download file with context
		if err := e.downloadFileWithContext(ctx, appID, file.Path); err != nil {
			if ctx.Err() == context.Canceled {
				return fmt.Errorf("download cancelled by user")
			}
			return fmt.Errorf("failed to download %s: %w", file.Path, err)
		}

		progress.DownloadedBytes += file.Size
		progress.Percentage = float64(progress.DownloadedBytes) / float64(progress.TotalBytes) * 100

		// Calculate speed
		elapsed := time.Since(startTime).Seconds()
		if elapsed > 0 {
			progress.Speed = int64(float64(progress.DownloadedBytes) / elapsed)
		}

		downloadedFiles = append(downloadedFiles, file)
	}

	// NOW create and save manifest (after all files downloaded)
	manifest, err := e.library.CreateManifest(appID, app.Name, app.Version, app.Executable)
	if err != nil {
		return err
	}

	manifest.Files = downloadedFiles
	manifest.CachedMetadata = app
	if err := e.library.SaveManifest(manifest); err != nil {
		return err
	}

	// Download and cache images
	e.cacheImages(appID, app)

	// Non-blocking send of completion status
	if progressChan != nil {
		progress.CompletedFiles = len(serverManifest.Files)
		progress.Percentage = 100
		progress.Status = "completed"
		select {
		case progressChan <- progress:
			// Sent successfully
		default:
			// Channel closed, download was probably cancelled
			log.Printf("Progress channel closed for %s, skipping completion update", appID)
		}
	}

	return nil
}

// Update updates an installed app
func (e *Engine) Update(appID string, progressChan chan<- *shared.DownloadProgress) error {
	updateInfo, err := e.CheckForUpdates(appID)
	if err != nil {
		return err
	}

	if updateInfo == nil {
		return nil // No update needed
	}

	// Fetch new manifest
	serverManifest, err := e.fetchManifest(appID)
	if err != nil {
		return err
	}

	// Get app name from manifest
	localManifest, _ := e.library.LoadManifest(appID)
	appName := appID
	if localManifest != nil {
		appName = localManifest.Name
	}

	// Download updated files
	progress := &shared.DownloadProgress{
		AppID:      appID,
		AppName:    appName,
		TotalFiles: len(updateInfo.FilesToUpdate),
		TotalBytes: updateInfo.UpdateSize,
		Status:     "downloading",
		IsUpdate:   true,
		Cancelable: false, // Updates cannot be cancelled
	}

	startTime := time.Now()

	for i, filePath := range updateInfo.FilesToUpdate {
		progress.CurrentFile = filePath
		progress.CompletedFiles = i

		// Non-blocking send to progress channel
		if progressChan != nil {
			select {
			case progressChan <- progress:
			default:
				log.Printf("Progress channel blocked for update %s", appID)
			}
		}

		if err := e.downloadFile(appID, filePath); err != nil {
			return fmt.Errorf("failed to download %s: %w", filePath, err)
		}

		// Find file size
		for _, f := range serverManifest.Files {
			if f.Path == filePath {
				progress.DownloadedBytes += f.Size
				break
			}
		}

		// Calculate speed
		elapsed := time.Since(startTime).Seconds()
		if elapsed > 0 {
			progress.Speed = int64(float64(progress.DownloadedBytes) / elapsed)
		}

		progress.Percentage = float64(progress.DownloadedBytes) / float64(progress.TotalBytes) * 100
	}

	// Update local manifest
	localManifest, _ = e.library.LoadManifest(appID)
	localManifest.Version = serverManifest.Version
	localManifest.Files = serverManifest.Files
	localManifest.LastVerified = time.Now()

	// Update cached metadata
	app, _ := e.fetchApp(appID)
	if app != nil {
		localManifest.CachedMetadata = app
		e.cacheImages(appID, app)
	}

	if err := e.library.SaveManifest(localManifest); err != nil {
		return err
	}

	// Non-blocking send of completion status
	if progressChan != nil {
		progress.CompletedFiles = len(updateInfo.FilesToUpdate)
		progress.Percentage = 100
		progress.Status = "completed"
		select {
		case progressChan <- progress:
		default:
			log.Printf("Progress channel closed for update %s", appID)
		}
	}

	return nil
}

// Verify validates all files and repairs corrupted ones
func (e *Engine) Verify(appID string, progressChan chan<- *shared.DownloadProgress) (*shared.ValidationResult, error) {
	localManifest, err := e.library.LoadManifest(appID)
	if err != nil {
		return nil, err
	}

	result := &shared.ValidationResult{
		TotalFiles: len(localManifest.Files),
	}

	progress := &shared.DownloadProgress{
		AppID:      appID,
		TotalFiles: len(localManifest.Files),
	}

	for i, file := range localManifest.Files {
		progress.CurrentFile = file.Path
		progress.CompletedFiles = i
		progress.Percentage = float64(i) / float64(len(localManifest.Files)) * 100

		// Non-blocking send to progress channel
		if progressChan != nil {
			select {
			case progressChan <- progress:
			default:
				log.Printf("Progress channel blocked for verify %s", appID)
			}
		}

		filePath := e.library.GetFilePath(appID, file.Path)

		// Check if file exists
		if !shared.FileExists(filePath) {
			result.MissingFiles = append(result.MissingFiles, file.Path)
			// Download missing file
			e.downloadFile(appID, file.Path)
			continue
		}

		// Verify hash
		hash, err := shared.CalculateFileHash(filePath)
		if err != nil || hash != file.Hash {
			result.CorruptedFiles = append(result.CorruptedFiles, file.Path)
			// Re-download corrupted file
			e.downloadFile(appID, file.Path)
			continue
		}

		result.ValidFiles++
	}

	result.Valid = len(result.MissingFiles) == 0 && len(result.CorruptedFiles) == 0

	// Update last verified time
	localManifest.LastVerified = time.Now()
	e.library.SaveManifest(localManifest)

	return result, nil
}

// fetchApp fetches app metadata from server
func (e *Engine) fetchApp(appID string) (*shared.App, error) {
	url := fmt.Sprintf("%s/api/apps/%s", e.serverURL, appID)

	resp, err := e.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var app shared.App
	if err := json.NewDecoder(resp.Body).Decode(&app); err != nil {
		return nil, err
	}

	return &app, nil
}

// fetchManifest fetches file manifest from server
func (e *Engine) fetchManifest(appID string) (*shared.FileManifest, error) {
	url := fmt.Sprintf("%s/api/apps/%s/manifest", e.serverURL, appID)

	resp, err := e.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var manifest shared.FileManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}

// downloadFile downloads a single file from server (legacy - calls downloadFileWithContext)
func (e *Engine) downloadFile(appID, relPath string) error {
	return e.downloadFileWithContext(context.Background(), appID, relPath)
}

// downloadFileWithContext downloads a single file from server with cancellable context using grab
func (e *Engine) downloadFileWithContext(ctx context.Context, appID, relPath string) error {
	url := fmt.Sprintf("%s/api/apps/%s/download/%s", e.serverURL, appID, relPath)
	filePath := e.library.GetFilePath(appID, relPath)

	// Ensure directory exists
	if err := shared.EnsureDir(filepath.Dir(filePath)); err != nil {
		return err
	}

	// Create grab request
	req, err := grab.NewRequest(filepath.Dir(filePath), url)
	if err != nil {
		return err
	}

	// Set filename explicitly
	req.Filename = filePath

	// Add context for cancellation
	req = req.WithContext(ctx)

	// Apply global bandwidth limit if set
	if e.rateLimiter != nil {
		req.RateLimiter = e.rateLimiter
		fmt.Printf("!!! Download rate limited to %d bytes/s for %s\n", e.bandwidthLimit, relPath)
	}

	// Start download
	fmt.Printf("!!! Starting grab download for %s - %s\n", appID, relPath)
	resp := e.grabClient.Do(req)

	// Store response for potential cancellation
	e.reqMutex.Lock()
	if e.activeReqs[appID] == nil {
		e.activeReqs[appID] = resp
	}
	e.reqMutex.Unlock()

	// Wait for download to complete or context to be cancelled
	select {
	case <-resp.Done:
		// Download completed (successfully or with error)
		e.reqMutex.Lock()
		delete(e.activeReqs, appID)
		e.reqMutex.Unlock()

		if err := resp.Err(); err != nil {
			// Clean up partial file in background to avoid blocking
			go func(path string) {
				if removeErr := os.Remove(path); removeErr != nil {
					log.Printf("Failed to remove partial file %s: %v", path, removeErr)
				}
			}(filePath)
			fmt.Printf("!!! Grab download failed for %s - %s: %v\n", appID, relPath, err)
			return err
		}

		fmt.Printf("!!! Grab download successful for %s - %s\n", appID, relPath)
		return nil

	case <-ctx.Done():
		// Context cancelled
		fmt.Printf("!!! Download cancelled for %s - %s\n", appID, relPath)
		e.reqMutex.Lock()
		delete(e.activeReqs, appID)
		e.reqMutex.Unlock()

		// Clean up partial file in background to avoid blocking
		go func(path string) {
			if err := os.Remove(path); err != nil {
				log.Printf("Failed to remove partial file %s: %v", path, err)
			} else {
				log.Printf("Removed partial file: %s", path)
			}
		}(filePath)

		return ctx.Err()
	}
}

// cacheImages downloads and caches app images
func (e *Engine) cacheImages(appID string, app *shared.App) error {
	if app.CoverImage != "" {
		e.downloadImage(appID, app.CoverImage, "cover.jpg")
	}

	for i, screenshot := range app.Screenshots {
		imageName := fmt.Sprintf("screenshot_%d.jpg", i)
		e.downloadImage(appID, screenshot, imageName)
	}

	return nil
}

// downloadImage downloads an image from server
func (e *Engine) downloadImage(appID, imageURL, filename string) error {
	url := e.serverURL + imageURL

	resp, err := e.client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download image: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return e.library.CacheImage(appID, filename, data)
}

// CancelDownload cancels an ongoing download IMMEDIATELY - NON BLOCKING
func (e *Engine) CancelDownload(appID string) error {
	log.Printf("!!! CancelDownload called for %s", appID)

	// Cancel the context in a goroutine to avoid any blocking
	if cancelFunc, exists := e.cancelFuncs[appID]; exists {
		log.Printf("!!! Calling context cancel for %s", appID)
		go func() {
			cancelFunc() // This will trigger ctx.Done() in downloadFileWithContext
			log.Printf("!!! Context cancel completed for %s", appID)
		}()
		delete(e.cancelFuncs, appID)
	} else {
		log.Printf("!!! No cancel func found for %s", appID)
	}

	// Clean up active requests map in goroutine
	go func() {
		e.reqMutex.Lock()
		delete(e.activeReqs, appID)
		e.reqMutex.Unlock()
		log.Printf("!!! Request map cleaned for %s", appID)
	}()

	log.Printf("!!! CancelDownload completed IMMEDIATELY for %s", appID)
	return nil
}

// PauseDownload pauses a download by canceling the context and marking it as paused
func (e *Engine) PauseDownload(appID string) error {
	log.Printf("!!! PauseDownload called for %s", appID)

	// Mark as paused first
	e.reqMutex.Lock()
	e.pausedDownloads[appID] = true
	e.reqMutex.Unlock()

	// Cancel the context in a goroutine to avoid blocking
	if cancelFunc, exists := e.cancelFuncs[appID]; exists {
		log.Printf("!!! Pausing download by canceling context for %s", appID)
		go func() {
			cancelFunc()
			log.Printf("!!! Context canceled for pause: %s", appID)
		}()
		delete(e.cancelFuncs, appID)
	}

	log.Printf("!!! Download paused for %s", appID)
	return nil
}

// ResumeDownload resumes a paused download
func (e *Engine) ResumeDownload(appID string) error {
	log.Printf("!!! ResumeDownload called for %s", appID)

	// Check if it was paused
	e.reqMutex.Lock()
	wasPaused := e.pausedDownloads[appID]
	delete(e.pausedDownloads, appID)
	e.reqMutex.Unlock()

	if !wasPaused {
		return fmt.Errorf("download was not paused")
	}

	// Note: The actual resume will be handled by the UI calling Update() again
	// We just remove the paused flag here
	log.Printf("!!! Download resume flag cleared for %s - UI should restart download", appID)
	return nil
}
