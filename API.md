# Beam API Documentation

REST API Dokumentation für Beam Server v1.0

**Base URL:** `http://localhost:8080/api`

## Authentication

Aktuell keine Authentifizierung erforderlich. In zukünftigen Versionen wird API-Key oder OAuth implementiert.

## Endpoints

### Apps

#### GET /api/apps
Listet alle verfügbaren Apps/Spiele auf.

**Query Parameters:**
- `type` (string, optional): Filter nach "game" oder "app"
- `featured` (boolean, optional): Nur Featured Apps
- `search` (string, optional): Suche in Name und Beschreibung
- `sort_by` (string, optional): "name", "release_date", "updated_at", "size"
- `sort_order` (string, optional): "asc" oder "desc"
- `limit` (int, optional): Anzahl der Ergebnisse
- `offset` (int, optional): Offset für Pagination

**Response:**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Super Game",
    "description": "An awesome game",
    "version": "1.0.0",
    "type": "game",
    "developer": "Game Studio",
    "publisher": "Big Publisher",
    "release_date": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-15T12:00:00Z",
    "created_at": "2024-01-01T00:00:00Z",
    "cover_image": "/uploads/images/cover.jpg",
    "screenshots": ["/uploads/images/screen1.jpg"],
    "tags": ["action", "fps", "multiplayer"],
    "executable": "game.exe",
    "size": 1073741824,
    "featured": true
  }
]
```

**Example:**
```bash
curl "http://localhost:8080/api/apps?type=game&featured=true"
```

---

#### GET /api/apps/:id
Gibt Details zu einer spezifischen App zurück.

**URL Parameters:**
- `id` (string, required): App UUID

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Super Game",
  "version": "1.0.0",
  ...
}
```

**Example:**
```bash
curl "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000"
```

**Error Responses:**
- `404 Not Found`: App existiert nicht

---

#### POST /api/apps
Erstellt eine neue App.

**Request Body:**
```json
{
  "name": "New Game",
  "description": "Game description",
  "version": "1.0.0",
  "type": "game",
  "developer": "Studio Name",
  "publisher": "Publisher Name",
  "release_date": "2024-01-01T00:00:00Z",
  "executable": "game.exe",
  "tags": ["action", "adventure"],
  "featured": false
}
```

**Response:**
```json
{
  "id": "generated-uuid",
  "name": "New Game",
  ...
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/apps \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Game",
    "version": "1.0.0",
    "type": "game",
    "executable": "game.exe"
  }'
```

---

#### PUT /api/apps/:id
Aktualisiert eine existierende App.

**URL Parameters:**
- `id` (string, required): App UUID

**Request Body:** Gleich wie POST

**Response:** Aktualisierte App

**Example:**
```bash
curl -X PUT http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"version": "1.1.0"}'
```

---

#### DELETE /api/apps/:id
Löscht eine App (inkl. aller Dateien).

**URL Parameters:**
- `id` (string, required): App UUID

**Response:**
```json
{
  "message": "App deleted successfully"
}
```

**Example:**
```bash
curl -X DELETE http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000
```

---

### Manifests

#### GET /api/apps/:id/manifest
Gibt das File-Manifest mit allen Dateien und Hashes zurück.

**URL Parameters:**
- `id` (string, required): App UUID

**Response:**
```json
{
  "app_id": "550e8400-e29b-41d4-a716-446655440000",
  "version": "1.0.0",
  "files": [
    {
      "path": "game.exe",
      "hash": "sha256-hash-here",
      "size": 10485760,
      "is_executable": true
    },
    {
      "path": "data/level1.dat",
      "hash": "sha256-hash-here",
      "size": 1048576,
      "is_executable": false
    }
  ],
  "updated_at": "2024-01-15T12:00:00Z",
  "total_size": 1073741824
}
```

**Example:**
```bash
curl "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000/manifest"
```

---

#### POST /api/apps/:id/manifest/regenerate
Regeneriert das Manifest basierend auf aktuellen Dateien im Storage.

**URL Parameters:**
- `id` (string, required): App UUID

**Response:** Neues Manifest (gleich wie GET)

**Example:**
```bash
curl -X POST "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000/manifest/regenerate"
```

---

### File Operations

#### GET /api/apps/:id/download/*filepath
Lädt eine spezifische Datei herunter.

**URL Parameters:**
- `id` (string, required): App UUID
- `filepath` (string, required): Relativer Dateipfad

**Response:** Binary file stream

**Example:**
```bash
curl -O "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000/download/game.exe"
```

---

#### POST /api/apps/:id/upload
Lädt eine einzelne Datei hoch.

**URL Parameters:**
- `id` (string, required): App UUID

**Form Data:**
- `file` (file, required): Die hochzuladende Datei
- `path` (string, required): Relativer Zielpfad

**Response:**
```json
{
  "message": "File uploaded successfully"
}
```

**Example:**
```bash
curl -X POST "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000/upload" \
  -F "file=@game.exe" \
  -F "path=game.exe"
```

---

#### POST /api/apps/:id/upload-image
Lädt ein Bild (Cover oder Screenshot) hoch.

**URL Parameters:**
- `id` (string, required): App UUID

**Form Data:**
- `image` (file, required): Bilddatei
- `type` (string, required): "cover" oder "screenshot"

**Response:**
```json
{
  "message": "Image uploaded successfully",
  "url": "/uploads/images/generated-filename.jpg"
}
```

**Example:**
```bash
curl -X POST "http://localhost:8080/api/apps/550e8400-e29b-41d4-a716-446655440000/upload-image" \
  -F "image=@cover.jpg" \
  -F "type=cover"
```

---

## Data Models

### App
```typescript
{
  id: string              // UUID
  name: string            // App name
  description: string     // Description
  version: string         // Semantic version
  type: string            // "game" or "app"
  developer: string       // Developer name
  publisher: string       // Publisher name
  release_date: datetime  // Release date
  updated_at: datetime    // Last update
  created_at: datetime    // Creation date
  cover_image: string     // URL to cover image
  screenshots: string[]   // URLs to screenshots
  tags: string[]          // Tags/categories
  executable: string      // Relative path to exe
  size: number            // Total size in bytes
  featured: boolean       // Featured flag
}
```

### FileManifest
```typescript
{
  app_id: string          // App UUID
  version: string         // App version
  files: FileInfo[]       // File list
  updated_at: datetime    // Last update
  total_size: number      // Total size in bytes
}
```

### FileInfo
```typescript
{
  path: string            // Relative file path
  hash: string            // SHA256 hash
  size: number            // File size in bytes
  is_executable: boolean  // Execute permission
}
```

## Error Responses

Alle Endpoints können folgende Errors zurückgeben:

### 400 Bad Request
```json
{
  "error": "Invalid request parameters"
}
```

### 404 Not Found
```json
{
  "error": "Resource not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error message"
}
```

## Rate Limiting

Aktuell kein Rate Limiting implementiert. Für Produktiv-Umgebungen sollte ein Reverse Proxy (Nginx) mit Rate Limiting vorgeschaltet werden.

## CORS

Der Server akzeptiert alle Origins (`Access-Control-Allow-Origin: *`). Für Produktiv-Umgebungen sollte dies eingeschränkt werden.

## Example Workflows

### Neue App hochladen (komplett)

```bash
# 1. App erstellen
APP_ID=$(curl -X POST http://localhost:8080/api/apps \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Game",
    "version": "1.0.0",
    "type": "game",
    "executable": "game.exe",
    "developer": "Me",
    "description": "My awesome game"
  }' | jq -r '.id')

# 2. Cover hochladen
curl -X POST "http://localhost:8080/api/apps/$APP_ID/upload-image" \
  -F "image=@cover.jpg" \
  -F "type=cover"

# 3. Dateien hochladen
for file in game/*; do
  curl -X POST "http://localhost:8080/api/apps/$APP_ID/upload" \
    -F "file=@$file" \
    -F "path=$(basename $file)"
done

# 4. Manifest generieren
curl -X POST "http://localhost:8080/api/apps/$APP_ID/manifest/regenerate"
```

### App aktualisieren

```bash
APP_ID="550e8400-e29b-41d4-a716-446655440000"

# 1. Version erhöhen
curl -X PUT "http://localhost:8080/api/apps/$APP_ID" \
  -H "Content-Type: application/json" \
  -d '{"version": "1.1.0"}'

# 2. Geänderte Dateien hochladen
curl -X POST "http://localhost:8080/api/apps/$APP_ID/upload" \
  -F "file=@updated_file.dat" \
  -F "path=data/updated_file.dat"

# 3. Manifest regenerieren
curl -X POST "http://localhost:8080/api/apps/$APP_ID/manifest/regenerate"
```

## Future Additions

Geplante API-Erweiterungen:

- `/api/auth/*` - User authentication
- `/api/users/*` - User management
- `/api/downloads/stats` - Download statistics
- `/api/apps/:id/reviews` - User reviews
- `/api/apps/:id/achievements` - Achievements
- WebSocket support für Live-Updates

---

**Version:** 1.0.0
**Last Updated:** 2024
