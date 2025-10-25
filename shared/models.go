package shared

import "time"

// App represents an application or game in the Beam platform
type App struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Type        string    `json:"type"` // "game" or "app"
	Developer   string    `json:"developer"`
	Publisher   string    `json:"publisher"`
	ReleaseDate time.Time `json:"release_date"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
	CoverImage  string    `json:"cover_image"`
	Screenshots []string  `json:"screenshots"`
	Tags        []string  `json:"tags"`
	Executable  string    `json:"executable"` // Main exe to launch
	Size        int64     `json:"size"`       // Total size in bytes
	Featured    bool      `json:"featured"`
}

// FileManifest contains file information for delta sync
type FileManifest struct {
	AppID     string         `json:"app_id"`
	Version   string         `json:"version"`
	Files     []FileInfo     `json:"files"`
	UpdatedAt time.Time      `json:"updated_at"`
	TotalSize int64          `json:"total_size"`
}

// FileInfo represents a single file with hash
type FileInfo struct {
	Path         string `json:"path"`          // Relative path
	Hash         string `json:"hash"`          // SHA256 hash
	Size         int64  `json:"size"`          // File size in bytes
	IsExecutable bool   `json:"is_executable"` // Execute permission flag
}

// LocalManifest is stored locally in BeamApps/app-name/manifest.json
type LocalManifest struct {
	AppID          string    `json:"app_id"`
	Name           string    `json:"name"`
	Version        string    `json:"version"`
	InstalledAt    time.Time `json:"installed_at"`
	LastVerified   time.Time `json:"last_verified"`
	InstallPath    string    `json:"install_path"`
	Executable     string    `json:"executable"`
	Files          []FileInfo `json:"files"`
	CachedMetadata *App      `json:"cached_metadata,omitempty"`
}

// UpdateInfo contains information about available updates
type UpdateInfo struct {
	AppID          string   `json:"app_id"`
	CurrentVersion string   `json:"current_version"`
	LatestVersion  string   `json:"latest_version"`
	UpdateSize     int64    `json:"update_size"` // Size of files to download
	FilesToUpdate  []string `json:"files_to_update"`
}

// DownloadProgress tracks download progress
type DownloadProgress struct {
	AppID           string  `json:"app_id"`
	AppName         string  `json:"app_name"`
	TotalFiles      int     `json:"total_files"`
	CompletedFiles  int     `json:"completed_files"`
	TotalBytes      int64   `json:"total_bytes"`
	DownloadedBytes int64   `json:"downloaded_bytes"`
	CurrentFile     string  `json:"current_file"`
	Percentage      float64 `json:"percentage"`
	Speed           int64   `json:"speed"`   // Bytes per second
	Status          string  `json:"status"`  // "downloading", "paused", "completed", "failed"
	IsUpdate        bool    `json:"is_update"` // true if this is an update, false if new install
	Cancelable      bool    `json:"cancelable"` // true if download can be cancelled
}

// AppFilter for filtering and sorting apps
type AppFilter struct {
	Type       string `json:"type"`        // "game", "app", or empty for all
	Featured   bool   `json:"featured"`    // Only featured apps
	Search     string `json:"search"`      // Search in name/description
	SortBy     string `json:"sort_by"`     // "name", "release_date", "updated_at", "size"
	SortOrder  string `json:"sort_order"`  // "asc" or "desc"
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// ValidationResult contains file validation results
type ValidationResult struct {
	Valid          bool     `json:"valid"`
	MissingFiles   []string `json:"missing_files"`
	CorruptedFiles []string `json:"corrupted_files"`
	TotalFiles     int      `json:"total_files"`
	ValidFiles     int      `json:"valid_files"`
}
