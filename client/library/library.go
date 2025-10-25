package library

import (
	"beam/shared"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Library struct {
	basePath string
}

func New(basePath string) (*Library, error) {
	if err := shared.EnsureDir(basePath); err != nil {
		return nil, err
	}
	return &Library{basePath: basePath}, nil
}

// GetAppPath returns the installation path for an app
func (l *Library) GetAppPath(appID string) string {
	return filepath.Join(l.basePath, appID)
}

// GetManifestPath returns the path to app's manifest
func (l *Library) GetManifestPath(appID string) string {
	return filepath.Join(l.GetAppPath(appID), "manifest.json")
}

// GetFilesPath returns the path to app's files directory
func (l *Library) GetFilesPath(appID string) string {
	return filepath.Join(l.GetAppPath(appID), "files")
}

// GetCachePath returns the path to app's cache directory
func (l *Library) GetCachePath(appID string) string {
	return filepath.Join(l.GetAppPath(appID), "cache")
}

// IsInstalled checks if an app is installed
func (l *Library) IsInstalled(appID string) bool {
	manifestPath := l.GetManifestPath(appID)
	return shared.FileExists(manifestPath)
}

// LoadManifest loads the local manifest for an app
func (l *Library) LoadManifest(appID string) (*shared.LocalManifest, error) {
	manifestPath := l.GetManifestPath(appID)

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}

	var manifest shared.LocalManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}

// SaveManifest saves the local manifest for an app
func (l *Library) SaveManifest(manifest *shared.LocalManifest) error {
	manifestPath := l.GetManifestPath(manifest.AppID)

	// Ensure directory exists
	if err := shared.EnsureDir(filepath.Dir(manifestPath)); err != nil {
		return err
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(manifestPath, data, 0644)
}

// CreateManifest creates a new local manifest
func (l *Library) CreateManifest(appID, name, version, executable string) (*shared.LocalManifest, error) {
	manifest := &shared.LocalManifest{
		AppID:       appID,
		Name:        name,
		Version:     version,
		InstalledAt: time.Now(),
		InstallPath: l.GetFilesPath(appID),
		Executable:  executable,
		Files:       []shared.FileInfo{},
	}

	// Ensure directories exist
	if err := shared.EnsureDir(l.GetFilesPath(appID)); err != nil {
		return nil, err
	}
	if err := shared.EnsureDir(l.GetCachePath(appID)); err != nil {
		return nil, err
	}

	if err := l.SaveManifest(manifest); err != nil {
		return nil, err
	}

	return manifest, nil
}

// GetInstalledApps returns list of all installed apps
func (l *Library) GetInstalledApps() ([]*shared.LocalManifest, error) {
	entries, err := os.ReadDir(l.basePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*shared.LocalManifest{}, nil
		}
		return nil, err
	}

	apps := []*shared.LocalManifest{}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifest, err := l.LoadManifest(entry.Name())
		if err != nil {
			continue // Skip invalid manifests
		}

		apps = append(apps, manifest)
	}

	return apps, nil
}

// Uninstall removes an app
func (l *Library) Uninstall(appID string) error {
	return os.RemoveAll(l.GetAppPath(appID))
}

// GetFilePath returns full path to a file within app
func (l *Library) GetFilePath(appID, relPath string) string {
	return filepath.Join(l.GetFilesPath(appID), relPath)
}

// SaveFile saves a file to the app directory
func (l *Library) SaveFile(appID, relPath string, data []byte) error {
	filePath := l.GetFilePath(appID, relPath)

	// Ensure directory exists
	if err := shared.EnsureDir(filepath.Dir(filePath)); err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// CacheImage saves an image to cache
func (l *Library) CacheImage(appID, imageName string, data []byte) error {
	cachePath := filepath.Join(l.GetCachePath(appID), imageName)

	if err := shared.EnsureDir(filepath.Dir(cachePath)); err != nil {
		return err
	}

	return os.WriteFile(cachePath, data, 0644)
}

// GetCachedImage returns path to cached image
func (l *Library) GetCachedImage(appID, imageName string) string {
	return filepath.Join(l.GetCachePath(appID), imageName)
}

// UpdateMetadata updates cached metadata in manifest
func (l *Library) UpdateMetadata(appID string, app *shared.App) error {
	manifest, err := l.LoadManifest(appID)
	if err != nil {
		return err
	}

	manifest.CachedMetadata = app
	return l.SaveManifest(manifest)
}
