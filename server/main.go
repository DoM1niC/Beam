package main

import (
	"beam/server/api"
	"beam/server/database"
	"beam/server/storage"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

type Config struct {
	Port        int    `json:"port"`
	StoragePath string `json:"storage_path"`
	UploadsPath string `json:"uploads_path"`
	Database    string `json:"database"`
	Host        string `json:"host"`
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		// Return default config
		return &Config{
			Port:        8080,
			StoragePath: "./storage",
			UploadsPath: "./uploads",
			Database:    "./beam.db",
			Host:        "0.0.0.0",
		}, nil
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func main() {
	log.Println("Starting Beam Server...")

	// Load configuration
	config, err := loadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	db, err := database.New(config.Database)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Initialize storage
	store, err := storage.New(config.StoragePath)
	if err != nil {
		log.Fatal("Failed to initialize storage:", err)
	}

	// Initialize API handler
	handler := api.NewHandler(db, store)

	// Setup Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API routes
	apiRoutes := router.Group("/api")
	{
		// App management
		apiRoutes.GET("/apps", handler.GetApps)
		apiRoutes.GET("/apps/:id", handler.GetApp)
		apiRoutes.POST("/apps", handler.CreateApp)
		apiRoutes.PUT("/apps/:id", handler.UpdateApp)
		apiRoutes.DELETE("/apps/:id", handler.DeleteApp)

		// Manifest and files
		apiRoutes.GET("/apps/:id/manifest", handler.GetManifest)
		apiRoutes.POST("/apps/:id/manifest/regenerate", handler.RegenerateManifest)
		apiRoutes.GET("/apps/:id/download/*filepath", handler.DownloadFile)
		apiRoutes.POST("/apps/:id/upload", handler.UploadFile)
		apiRoutes.POST("/apps/:id/upload-image", handler.UploadImage)
		apiRoutes.POST("/apps/:id/import-path", handler.ImportFromPath)
	}

	// Serve static files (uploads)
	router.Static("/uploads", config.UploadsPath)

	// Serve admin interface
	router.Static("/admin", "./web/admin")
	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/admin")
	})

	// Start server
	addr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	log.Printf("Server running on http://%s", addr)
	log.Printf("Admin interface: http://%s/admin", addr)
	log.Printf("API endpoint: http://%s/api", addr)

	if err := router.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
