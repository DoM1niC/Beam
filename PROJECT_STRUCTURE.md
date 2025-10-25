# Beam - Projektstruktur

Detaillierte Übersicht über die Beam-Projektstruktur.

## Verzeichnisbaum

```
Beam/
│
├── server/                          # Backend Server
│   ├── main.go                     # Server Entry Point
│   ├── config.json                 # Server-Konfiguration
│   ├── beam.db                     # SQLite Datenbank (wird erstellt)
│   │
│   ├── api/                        # REST API Layer
│   │   └── handlers.go            # HTTP Handler für alle Endpoints
│   │
│   ├── database/                   # Datenbank Layer
│   │   └── database.go            # SQLite CRUD Operations
│   │
│   ├── storage/                    # File Storage Layer
│   │   └── storage.go             # Datei-Management & Manifest-Generierung
│   │
│   └── web/                        # Web Interface
│       └── admin/                  # Admin Panel
│           ├── index.html         # Admin UI
│           └── app.js             # Admin Frontend Logic
│
├── client/                          # Native Client
│   ├── main.go                     # Client Entry Point mit WebView
│   │
│   ├── api/                        # API Client Layer
│   │   └── api.go                 # Server Communication
│   │
│   ├── config/                     # Configuration Management
│   │   └── config.go              # Config laden/speichern
│   │
│   ├── library/                    # Library Management
│   │   └── library.go             # BeamApps Verwaltung
│   │
│   ├── sync/                       # Delta Sync Engine
│   │   └── sync.go                # Download & Update Logic
│   │
│   ├── launcher/                   # App Launcher
│   │   └── launcher.go            # Spiele starten & Shortcuts
│   │
│   └── ui/                         # Embedded Web UI
│       ├── index.html             # Store/Library UI
│       └── client.js              # Frontend Logic
│
├── shared/                          # Gemeinsamer Code
│   ├── models.go                   # Datenstrukturen
│   └── utils.go                    # Hilfsfunktionen
│
├── examples/                        # Beispiele
│   └── test-app/                   # Test-Anwendung
│       ├── README.md
│       ├── test-game.bat
│       ├── config.ini
│       └── data/
│           └── level1.dat
│
├── build.bat                        # Windows Build Script
├── build.sh                         # Linux Build Script
├── go.mod                          # Go Dependencies
├── go.sum                          # Dependency Checksums
│
├── README.md                        # Projekt-Übersicht
├── INSTALL.md                       # Installations-Anleitung
├── USAGE.md                         # Nutzungs-Anleitung
├── QUICKSTART.md                    # Schnellstart-Guide
├── API.md                          # API Dokumentation
├── LICENSE                         # MIT Lizenz
├── .gitignore                      # Git Ignore Rules
└── PROJECT_STRUCTURE.md             # Diese Datei
```

## Komponenten-Übersicht

### Server-Komponenten

#### `server/main.go`
- Initialisiert Datenbank, Storage und API
- Startet Gin HTTP Server
- CORS Middleware
- Bindet alle Routes

#### `server/api/handlers.go`
**REST API Endpoints:**
- `GET /api/apps` - Apps auflisten
- `POST /api/apps` - App erstellen
- `PUT /api/apps/:id` - App aktualisieren
- `DELETE /api/apps/:id` - App löschen
- `GET /api/apps/:id/manifest` - File-Manifest abrufen
- `POST /api/apps/:id/manifest/regenerate` - Manifest neu generieren
- `GET /api/apps/:id/download/*filepath` - Datei herunterladen
- `POST /api/apps/:id/upload` - Datei hochladen
- `POST /api/apps/:id/upload-image` - Bild hochladen

#### `server/database/database.go`
**Datenbank-Operationen:**
- `New()` - Datenbank initialisieren
- `CreateApp()` - App in DB speichern
- `UpdateApp()` - App aktualisieren
- `GetApp()` - App laden
- `GetAllApps()` - Apps mit Filter laden
- `DeleteApp()` - App löschen

**Features:**
- SQLite als eingebettete DB
- Automatisches Schema-Setup
- JSON-Serialisierung für Arrays
- Indizes für Performance

#### `server/storage/storage.go`
**File Storage:**
- `SaveFile()` - Datei speichern
- `GetFile()` - Datei laden
- `GenerateManifest()` - Manifest mit Hashes generieren
- `SaveManifest()` / `LoadManifest()` - Manifest verwalten
- `DeleteApp()` - App-Dateien löschen
- `CopyDirectory()` - Ordner kopieren

**Features:**
- SHA256 Hash-Berechnung
- Dateisystem-Organisation
- Manifest-Caching

#### `server/web/admin/`
**Admin Interface:**
- Moderne UI mit TailwindCSS
- App-Verwaltung (CRUD)
- Datei-Upload mit Progress
- Bild-Upload (Cover, Screenshots)
- Filter & Suche
- Responsive Design

### Client-Komponenten

#### `client/main.go`
- Initialisiert Config, Library, API
- Erstellt WebView Window
- Bindet Go-Funktionen an JavaScript
- Embedded UI laden
- Event-Loop

#### `client/api/api.go`
**Server Communication:**
- `GetApps()` - Apps vom Server abrufen
- `GetAppDetails()` - App-Details laden
- `Install()` - App installieren
- `Update()` - App aktualisieren
- `Verify()` - Dateien verifizieren
- `Launch()` - App starten
- `CheckUpdates()` - Updates prüfen

#### `client/config/config.go`
**Konfiguration:**
- `Load()` - Config laden oder erstellen
- `Save()` - Config speichern
- Default-Werte
- `~/.beam/config.json` Verwaltung

#### `client/library/library.go`
**BeamApps Management:**
- `IsInstalled()` - Installations-Status prüfen
- `LoadManifest()` / `SaveManifest()` - Lokales Manifest
- `GetInstalledApps()` - Alle installierten Apps
- `Uninstall()` - App deinstallieren
- `CacheImage()` - Bilder cachen
- `UpdateMetadata()` - Metadaten aktualisieren

**Ordner-Struktur:**
```
BeamApps/
├── {app-id}/
│   ├── manifest.json      # Lokales Manifest
│   ├── files/            # Spiel-Dateien
│   │   ├── game.exe
│   │   └── data/
│   └── cache/            # Gecachte Bilder
│       ├── cover.jpg
│       └── screenshot_0.jpg
```

#### `client/sync/sync.go`
**Delta-Sync Engine:**
- `CheckForUpdates()` - Verfügbare Updates prüfen
- `Install()` - Komplette Installation
- `Update()` - Nur geänderte Dateien laden
- `Verify()` - Dateien validieren & reparieren
- `downloadFile()` - Einzelne Datei laden
- `cacheImages()` - Bilder cachen

**Delta-Sync Algorithmus:**
1. Lokales Manifest laden
2. Server-Manifest abrufen
3. File-Hashes vergleichen
4. Liste der zu ladenden Dateien erstellen
5. Nur geänderte Dateien herunterladen
6. Lokales Manifest aktualisieren

#### `client/launcher/launcher.go`
**App Launcher:**
- `Launch()` - Spiel/App starten
- `CreateShortcut()` - Desktop-Verknüpfung
- Platform-spezifische Shortcuts:
  - Windows: `.lnk` via PowerShell
  - Linux: `.desktop` Datei

#### `client/ui/`
**Frontend Interface:**
- Store-Ansicht mit Filtern
- Library-Verwaltung
- Download-Progress
- App-Details
- Responsive Design
- Real-time Updates

### Shared-Komponenten

#### `shared/models.go`
**Datenmodelle:**
- `App` - App/Spiel Metadaten
- `FileManifest` - Dateiliste mit Hashes
- `FileInfo` - Einzelne Datei-Info
- `LocalManifest` - Lokale Installation
- `UpdateInfo` - Update-Informationen
- `DownloadProgress` - Download-Status
- `AppFilter` - Such-/Filter-Parameter
- `ValidationResult` - Validierungs-Ergebnis

#### `shared/utils.go`
**Hilfsfunktionen:**
- `CalculateFileHash()` - SHA256 Hash
- `EnsureDir()` - Ordner erstellen
- `IsExecutable()` - Ausführ-Rechte prüfen
- `GetFileSize()` - Dateigröße
- `CopyFile()` - Datei kopieren
- `FileExists()` - Existenz prüfen

## Datenfluss

### Installation einer App

```
Client                           Server
  │                                │
  ├─ GET /api/apps/{id} ──────────>│
  │<─────────── App Metadata ──────┤
  │                                │
  ├─ GET /api/apps/{id}/manifest ─>│
  │<─────── FileManifest ──────────┤
  │                                │
  │  (Für jede Datei im Manifest)  │
  ├─ GET /api/apps/{id}/download/─>│
  │  file.dat                      │
  │<─────── Binary Data ───────────┤
  │                                │
  │  (Manifest lokal speichern)    │
  ├─ Save to BeamApps/{id}/       │
  │                                │
```

### Update einer App

```
Client                           Server
  │                                │
  ├─ GET /api/apps/{id}/manifest ─>│
  │<─────── New Manifest ──────────┤
  │                                │
  │  (Hash-Vergleich)              │
  │  Local: abc123                 │
  │  Server: def456 → Download!    │
  │                                │
  ├─ GET /api/apps/{id}/download/─>│
  │  changed_file.dat              │
  │<─────── Binary Data ───────────┤
  │                                │
  │  (Nur geänderte Dateien!)      │
  │                                │
```

## Build-Prozess

### Windows Build

```batch
build.bat
  │
  ├─ cd server
  ├─ go build -o beam-server.exe
  │
  ├─ cd ../client
  └─ go build -ldflags="-H windowsgui" -o beam-client.exe
```

**Flags:**
- `-H windowsgui` - Versteckt Console-Fenster

### Linux Build

```bash
build.sh
  │
  ├─ cd server
  ├─ go build -o beam-server
  │
  ├─ cd ../client
  └─ go build -o beam-client
```

## Technologie-Stack

### Backend
- **Go 1.21+** - Programmiersprache
- **Gin** - HTTP Framework
- **SQLite** - Eingebettete Datenbank
- **go-sqlite3** - SQLite Driver

### Frontend
- **HTML5** - Markup
- **TailwindCSS** - Styling
- **Vanilla JavaScript** - Logik
- **Font Awesome** - Icons

### Client
- **webview_go** - Native WebView
- **embed** - Embedded Files
- **Go Standard Library** - Alles andere

## Performance-Überlegungen

### Server
- SQLite Indizes für schnelle Queries
- Datei-Streaming für große Downloads
- Manifest-Caching
- Effiziente Hash-Berechnung

### Client
- Parallele Downloads möglich
- Inkrementelle Updates
- Bild-Caching
- Lazy Loading im UI

### Network
- Nur geänderte Dateien übertragen
- Komprimierung möglich (TODO)
- Resume-Support möglich (TODO)

## Sicherheit

### Aktuell
- Keine Authentifizierung
- Alle Endpoints öffentlich
- CORS: Allow all

### Geplant
- API-Key Authentifizierung
- User-Accounts
- HTTPS Support
- Rate Limiting
- Input Validation

## Erweiterbarkeit

Das Projekt ist modular aufgebaut:

1. **Neue API Endpoints**: `server/api/handlers.go` erweitern
2. **Neue Features**: Eigene Module in `server/` oder `client/`
3. **UI Anpassungen**: `web/admin/` oder `client/ui/` bearbeiten
4. **Neue Datenmodelle**: `shared/models.go` erweitern

## Testing

Aktuell keine Unit-Tests implementiert.

**Geplant:**
- Unit Tests für `shared/`
- Integration Tests für API
- E2E Tests für Client-Server Interaktion

## Deployment

### Development
```bash
# Terminal 1
cd server && go run main.go

# Terminal 2
cd client && go run main.go
```

### Production
```bash
# Build
./build.sh  # oder build.bat

# Run Server (z.B. mit systemd)
cd server && ./beam-server

# Distribute Client
# beam-client binary an User verteilen
```

---

**Projekt-Version:** 1.0.0
**Letzte Aktualisierung:** 2024
