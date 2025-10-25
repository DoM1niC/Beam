# Beam - Open Source Game Launcher Platform

<div align="center">

![Beam Logo](https://via.placeholder.com/150x150/9333ea/ffffff?text=BEAM)

**A modern, open-source alternative to Steam and Epic Games Launcher**

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-blue)]()

[Features](#features) • [Quick Start](#quick-start) • [Documentation](#documentation) • [Screenshots](#screenshots) • [Contributing](#contributing)

</div>

---

## Overview

**Beam** is a complete game distribution platform built with Go and modern web technologies. It provides everything you need to distribute, manage, and play games and applications, similar to Steam or Epic Games Launcher, but completely open source and self-hosted.

### Key Highlights

- 🚀 **Native Client** - Cross-platform launcher with embedded WebUI
- 📦 **Smart Updates** - Delta-sync downloads only changed files
- 🎮 **Game Management** - Install, update, launch, and verify games
- 🔧 **Admin Interface** - Beautiful web UI for managing your game library
- 💾 **Offline Support** - Play and browse your library offline
- 🔒 **File Verification** - SHA256 hash-based integrity checking
- 🌐 **Self-Hosted** - Complete control over your platform

## Features

### Server (Backend)

✅ **REST API** for managing applications and games
✅ **File-based storage** with metadata in SQLite
✅ **Delta-sync system** - only changed files are downloaded
✅ **Cross-platform** - Windows and Linux support
✅ **Web-based admin interface** with TailwindCSS
✅ **Image management** - cover art and screenshots
✅ **Tagging and categorization** - organize your library
✅ **Version tracking** - automatic update detection
✅ **Featured apps** - highlight special content

### Client (Launcher)

✅ **Native application** - built with Go + webview
✅ **Modern UI** - responsive design with TailwindCSS
✅ **Smart downloads** - only download what changed
✅ **Library management** - local `BeamApps` folder structure
✅ **File integrity** - automatic validation and repair
✅ **Shortcuts** - create desktop shortcuts
✅ **Offline mode** - cached metadata and images
✅ **Real-time progress** - download progress tracking
✅ **Auto-updates** - configurable update checking
✅ **Search & filter** - find games and apps easily

## Architecture

```
beam/
├── server/              # Backend Server
│   ├── main.go         # Server entry point
│   ├── api/            # REST API handlers
│   ├── database/       # SQLite database layer
│   ├── storage/        # File storage & manifest generation
│   ├── web/            # Admin web interface
│   │   └── admin/      # HTML/JS/CSS frontend
│   ├── config.json     # Server configuration
│   └── beam.db         # SQLite database (created on first run)
│
├── client/             # Native Client
│   ├── main.go        # Client entry point with webview
│   ├── api/           # API client for server communication
│   ├── sync/          # Delta-sync engine
│   ├── library/       # Local library management
│   ├── launcher/      # Game launcher & shortcuts
│   ├── config/        # Configuration management
│   └── ui/            # Embedded web UI (HTML/JS/CSS)
│
├── shared/            # Shared code
│   ├── models.go     # Data structures
│   └── utils.go      # Utility functions
│
├── build.bat         # Windows build script
├── build.sh          # Linux/Mac build script
├── go.mod            # Go dependencies
└── README.md         # This file
```

## Quick Start

### Server Setup

```bash
# Build server
cd server
go build -o beam-server

# Run server
./beam-server
# Server runs on http://localhost:8080
# Admin interface: http://localhost:8080/admin
```

### Client Setup

```bash
# Build client
cd client
go build -o beam-client

# Run client
./beam-client
```

## How It Works

### Delta Sync System
- Server calculates SHA256 hash for each file
- Client compares local file hashes with server
- Only modified/new files are downloaded
- Supports forced validation for corrupted files

### Local Library Structure
```
BeamApps/
├── game-name/
│   ├── manifest.json    # Version info, metadata
│   ├── files/           # Actual game files
│   └── cache/           # Cached images
└── another-game/
    └── ...
```

### Version Management
- Server tracks versions for each app
- Client checks for updates on startup
- Automatic background updates (configurable)
- Manual update checking available

## API Endpoints

### Server API
- `GET /api/apps` - List all apps
- `GET /api/apps/:id` - Get app details
- `GET /api/apps/:id/manifest` - Get file manifest with hashes
- `GET /api/apps/:id/download/:file` - Download specific file
- `POST /api/apps` - Create new app (admin)
- `PUT /api/apps/:id` - Update app (admin)
- `DELETE /api/apps/:id` - Delete app (admin)

## Configuration

### Server Config (`server/config.json`)
```json
{
  "port": 8080,
  "storage_path": "./storage",
  "database": "./beam.db"
}
```

### Client Config (`~/.beam/config.json`)
```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

## Development

### Prerequisites
- Go 1.21 or higher
- Node.js (for frontend development)
- GCC (for CGO - required by webview)

### Building from Source

```bash
# Install dependencies
go mod download

# Build server
cd server && go build -o beam-server

# Build client
cd client && go build -o beam-client
```

## License

MIT License - See LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Roadmap

- [ ] User authentication and accounts
- [ ] Cloud save synchronization
- [ ] Achievements system
- [ ] Social features (friends, chat)
- [ ] Workshop/Mod support
- [ ] Multi-language support
- [ ] Dark/Light theme toggle
- [ ] Bandwidth limiting
- [ ] P2P distribution option
