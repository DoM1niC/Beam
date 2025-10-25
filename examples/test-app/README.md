# Test App für Beam

Dies ist eine einfache Test-Anwendung zum Testen der Beam-Plattform.

## Inhalt

- `test-game.exe` - Einfaches Testprogramm
- `data/` - Beispiel-Daten
- `config.ini` - Beispiel-Konfiguration

## Installation auf Beam Server

### Methode 1: Admin Interface

1. Öffne http://localhost:8080/admin
2. Klicke "Add New App"
3. Fülle aus:
   - Name: Test Game
   - Version: 1.0.0
   - Type: game
   - Executable: test-game.exe
   - Developer: Beam Test
   - Description: A simple test application
4. Upload diesen Ordner als Files
5. Regenerate Manifest

### Methode 2: API (Bash)

```bash
#!/bin/bash

# App erstellen
APP_ID=$(curl -X POST http://localhost:8080/api/apps \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Game",
    "version": "1.0.0",
    "type": "game",
    "executable": "test-game.exe",
    "developer": "Beam Test",
    "description": "A simple test application",
    "tags": ["test", "demo"]
  }' | jq -r '.id')

echo "Created app with ID: $APP_ID"

# Dateien hochladen
find . -type f | while read file; do
  rel_path=${file#./}
  echo "Uploading: $rel_path"
  curl -X POST "http://localhost:8080/api/apps/$APP_ID/upload" \
    -F "file=@$file" \
    -F "path=$rel_path"
done

# Manifest generieren
curl -X POST "http://localhost:8080/api/apps/$APP_ID/manifest/regenerate"

echo "Test app uploaded successfully!"
```

## Test-Szenarien

### 1. Installation testen
- Öffne Beam Client
- Finde "Test Game" im Store
- Klicke Install
- Prüfe Download-Progress

### 2. Update testen
- Ändere `data/level1.dat`
- Erhöhe Version auf 1.1.0 im Admin Panel
- Upload neue Datei
- Regenerate Manifest
- Client sollte Update erkennen
- Nur `level1.dat` sollte heruntergeladen werden

### 3. Verification testen
- Lösche `data/level1.dat` aus BeamApps
- Öffne App Details im Client
- Klicke "Verify Files"
- Datei sollte neu heruntergeladen werden

### 4. Launch testen
- Klicke "Play" in Library
- Test-Programm sollte starten
