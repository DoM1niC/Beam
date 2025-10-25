package api

import (
	"beam/server/database"
	"beam/server/storage"
	"beam/shared"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	db      *database.Database
	storage *storage.Storage
}

func NewHandler(db *database.Database, storage *storage.Storage) *Handler {
	return &Handler{
		db:      db,
		storage: storage,
	}
}

// GetApps returns list of apps with optional filtering
func (h *Handler) GetApps(c *gin.Context) {
	// Manual query parameter extraction
	filter := &shared.AppFilter{
		Type:      c.Query("type"),
		Search:    c.Query("search"),
		SortBy:    c.Query("sort_by"),
		SortOrder: c.Query("sort_order"),
		Featured:  c.Query("featured") == "true",
	}

	apps, err := h.db.GetAllApps(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, apps)
}

// GetApp returns a single app by ID
func (h *Handler) GetApp(c *gin.Context) {
	id := c.Param("id")

	app, err := h.db.GetApp(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	c.JSON(http.StatusOK, app)
}

// CreateApp creates a new app
func (h *Handler) CreateApp(c *gin.Context) {
	var app shared.App
	if err := c.ShouldBindJSON(&app); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate ID if not provided
	if app.ID == "" {
		app.ID = uuid.New().String()
	}

	// Initialize empty arrays if nil
	if app.Screenshots == nil {
		app.Screenshots = []string{}
	}
	if app.Tags == nil {
		app.Tags = []string{}
	}

	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()

	if err := h.db.CreateApp(&app); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, app)
}

// UpdateApp updates an existing app
func (h *Handler) UpdateApp(c *gin.Context) {
	id := c.Param("id")

	// Get existing app first
	existingApp, err := h.db.GetApp(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	var app shared.App
	if err := c.ShouldBindJSON(&app); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Preserve images if not provided in update
	if app.CoverImage == "" {
		app.CoverImage = existingApp.CoverImage
	}
	if len(app.Screenshots) == 0 {
		app.Screenshots = existingApp.Screenshots
	}

	app.ID = id
	app.UpdatedAt = time.Now()
	app.CreatedAt = existingApp.CreatedAt

	if err := h.db.UpdateApp(&app); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Regenerate manifest if version changed
	manifest, err := h.storage.GenerateManifest(app.ID, app.Version)
	if err == nil {
		manifest.UpdatedAt = time.Now()
		h.storage.SaveManifest(manifest)
	}

	c.JSON(http.StatusOK, app)
}

// DeleteApp deletes an app
func (h *Handler) DeleteApp(c *gin.Context) {
	id := c.Param("id")

	if err := h.db.DeleteApp(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Delete files
	h.storage.DeleteApp(id)

	c.JSON(http.StatusOK, gin.H{"message": "App deleted successfully"})
}

// GetManifest returns the file manifest for an app
func (h *Handler) GetManifest(c *gin.Context) {
	id := c.Param("id")

	manifest, err := h.storage.LoadManifest(id)
	if err != nil {
		// Try to generate manifest if it doesn't exist
		app, err := h.db.GetApp(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
			return
		}

		manifest, err = h.storage.GenerateManifest(id, app.Version)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate manifest"})
			return
		}

		manifest.UpdatedAt = time.Now()
		h.storage.SaveManifest(manifest)
	}

	c.JSON(http.StatusOK, manifest)
}

// DownloadFile serves a specific file from an app
func (h *Handler) DownloadFile(c *gin.Context) {
	appID := c.Param("id")
	filePath := c.Param("filepath")

	file, err := h.storage.GetFile(appID, filePath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	defer file.Close()

	c.Header("Content-Disposition", "attachment; filename="+filepath.Base(filePath))
	c.Header("Content-Type", "application/octet-stream")
	c.File(h.storage.GetFilePath(appID, filePath))
}

// UploadFile uploads a file to an app
func (h *Handler) UploadFile(c *gin.Context) {
	appID := c.Param("id")
	relPath := c.PostForm("path")

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not open file"})
		return
	}
	defer src.Close()

	if err := h.storage.SaveFile(appID, relPath, src); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File uploaded successfully"})
}

// UploadImage handles cover image and screenshot uploads
func (h *Handler) UploadImage(c *gin.Context) {
	appID := c.Param("id")
	imageType := c.PostForm("type") // "cover" or "screenshot"

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image provided"})
		return
	}

	// Save to uploads directory
	filename := uuid.New().String() + filepath.Ext(file.Filename)
	uploadPath := filepath.Join("uploads", "images", filename)

	if err := shared.EnsureDir(filepath.Dir(uploadPath)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := c.SaveUploadedFile(file, uploadPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update app metadata
	app, err := h.db.GetApp(appID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	imageURL := "/uploads/images/" + filename

	if imageType == "cover" {
		app.CoverImage = imageURL
	} else if imageType == "screenshot" {
		app.Screenshots = append(app.Screenshots, imageURL)
	}

	if err := h.db.UpdateApp(app); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Image uploaded successfully",
		"url":     imageURL,
	})
}

// RegenerateManifest forces regeneration of manifest for an app
func (h *Handler) RegenerateManifest(c *gin.Context) {
	id := c.Param("id")

	app, err := h.db.GetApp(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	manifest, err := h.storage.GenerateManifest(id, app.Version)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	manifest.UpdatedAt = time.Now()
	if err := h.storage.SaveManifest(manifest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update app size
	app.Size = manifest.TotalSize
	h.db.UpdateApp(app)

	c.JSON(http.StatusOK, manifest)
}

// ImportFromPath imports files from a local file system path
func (h *Handler) ImportFromPath(c *gin.Context) {
	appID := c.Param("id")

	var request struct {
		Path string `json:"path" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path is required"})
		return
	}

	// Check if app exists
	app, err := h.db.GetApp(appID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	// Copy directory from path to storage
	if err := h.storage.CopyDirectory(appID, request.Path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to import files: " + err.Error()})
		return
	}

	// Generate manifest
	manifest, err := h.storage.GenerateManifest(appID, app.Version)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate manifest: " + err.Error()})
		return
	}

	manifest.UpdatedAt = time.Now()
	if err := h.storage.SaveManifest(manifest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update app size
	app.Size = manifest.TotalSize
	h.db.UpdateApp(app)

	c.JSON(http.StatusOK, gin.H{
		"message":     "Files imported successfully",
		"total_files": len(manifest.Files),
		"total_size":  manifest.TotalSize,
	})
}
