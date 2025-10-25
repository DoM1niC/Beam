# Beam Quick Start Guide

Schnelleinstieg für Beam - in 5 Minuten einsatzbereit!

## Voraussetzungen

- Go 1.21+ installiert
- GCC/MinGW für Windows (CGO Support)

### Windows
```bash
# MinGW-w64 installieren von: https://www.mingw-w64.org/
# Oder mit Chocolatey:
choco install mingw
```

### Linux (Ubuntu/Debian)
```bash
sudo apt-get install build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
```

## Installation in 3 Schritten

### 1. Dependencies installieren
```bash
go mod download
```

### 2. Projekt bauen

**Windows:**
```bash
build.bat
```

**Linux:**
```bash
chmod +x build.sh
./build.sh
```

### 3. Server starten

**Windows:**
```bash
cd server
beam-server.exe
```

**Linux:**
```bash
cd server
./beam-server
```

Server läuft jetzt auf: http://localhost:8080

## Erstes Spiel hinzufügen

1. Öffne im Browser: http://localhost:8080/admin
2. Klicke auf **"Add New App"**
3. Fülle die Felder aus:
   - Name: "Mein Spiel"
   - Version: "1.0.0"
   - Type: "Game"
   - Executable: "game.exe"
4. Klicke **"Save"**
5. Klicke **"Files"** → Wähle Spiel-Ordner → **"Upload"**
6. Klicke **"Manifest"** um die Dateiliste zu generieren

## Client starten

**Neues Terminal öffnen:**

**Windows:**
```bash
cd client
beam-client.exe
```

**Linux:**
```bash
cd client
./beam-client
```

Der Beam Launcher öffnet sich automatisch!

## Nächste Schritte

- Browse Store → Finde dein hochgeladenes Spiel
- Klicke auf das Spiel → **"Install"**
- Nach Download: Library → **"Play"**

## Konfiguration

### Server Einstellungen
`server/config.json`:
```json
{
  "port": 8080,
  "storage_path": "./storage",
  "uploads_path": "./uploads",
  "database": "./beam.db",
  "host": "0.0.0.0"
}
```

### Client Einstellungen
`~/.beam/config.json` (wird automatisch erstellt):
```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

## Über das Netzwerk nutzen

### Server für LAN freigeben

1. Finde deine Server IP:
```bash
# Windows
ipconfig

# Linux
ip addr show
```

2. Update Client Config (`~/.beam/config.json`):
```json
{
  "server_url": "http://192.168.1.100:8080"
}
```

3. Firewall öffnen:
```bash
# Windows
netsh advfirewall firewall add rule name="Beam" dir=in action=allow protocol=TCP localport=8080

# Linux
sudo ufw allow 8080/tcp
```

## Troubleshooting

### Server startet nicht
- Port 8080 bereits belegt? → Ändere Port in `config.json`
- Database Error? → Lösche `beam.db` und starte neu

### Client verbindet nicht
- Server läuft? → Prüfe http://localhost:8080/api/apps im Browser
- Falsche URL? → Prüfe `server_url` in `~/.beam/config.json`

### Build-Fehler

**Windows - CGO Error:**
```bash
# MinGW installieren und zu PATH hinzufügen
set CGO_ENABLED=1
```

**Linux - WebView Error:**
```bash
# WebKit installieren
sudo apt-get install libwebkit2gtk-4.0-dev
```

## Features testen

### Delta-Sync
1. Ändere eine Datei im Server-Storage
2. Erhöhe Version im Admin Panel
3. Klicke "Regenerate Manifest"
4. Client erkennt Update und lädt nur geänderte Datei!

### Datei-Verifizierung
1. Lösche eine Spiel-Datei in `BeamApps/`
2. Im Client: App Details → **"Verify Files"**
3. Client lädt fehlende Datei nach!

### Offline-Modus
1. Stoppe Server
2. Client kann weiterhin:
   - Library durchsuchen
   - Spiele starten
   - Gecachte Bilder anzeigen

## Weitere Dokumentation

- [INSTALL.md](INSTALL.md) - Detaillierte Installation
- [USAGE.md](USAGE.md) - Vollständige Nutzungsanleitung
- [README.md](README.md) - Projekt-Übersicht

## Support

Bei Problemen:
- GitHub Issues erstellen
- Logs prüfen (Server-Console, Client-Console)
- Dokumentation lesen

Viel Spaß mit Beam! 🚀
