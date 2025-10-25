# Beam Changelog

## Version 1.0 - Aktuelle Version

### ✅ Implementiert

#### Backend Server
- ✅ REST API mit Gin Framework
- ✅ SQLite Datenbank
- ✅ Delta-Sync Manifest-System
- ✅ **Port 3030** (Standard)
- ✅ File-Import über Pfad-Angabe
- ✅ Admin Web-Interface mit TailwindCSS
- ✅ Bild-Upload (Cover & Screenshots)
- ✅ **Filter funktionieren**: Type, Search, Sort, Featured
- ✅ **Bilder bleiben beim Edit erhalten**

#### Native Client
- ✅ Cross-platform (Windows/Linux)
- ✅ WebView-basierte UI
- ✅ Config-Datei Support (`config.json`)
- ✅ **Server Online/Offline Status** (Live-Anzeige)
- ✅ Store Browse mit allen Filtern
- ✅ Library Management
- ✅ **Launch-Fix**: Absolute Pfade
- ✅ Deutsches Datumsformat
- ✅ Bandwidth Limiter (Basis implementiert)

### 🚧 In Arbeit (für v1.1)

#### Download-Features
- 🔨 **Download-Progress UI** mit Fortschrittsbalken
- 🔨 **Speed-Anzeige** (Mbps/Kbps/Gbps)
- 🔨 **Live-Updates** während Download
- 🔨 **Bandwidth-Drosselung** (UI & Config)

#### Context-Menu Features
- 🔨 **Rechtsklick-Menü** auf Apps
  - Verknüpfung erstellen
  - Dateien verifizieren
  - Deinstallieren
  - Im Explorer öffnen

#### UI Verbesserungen
- 🔨 **Download-Tab**: Fortschrittsbalken pro App
- 🔨 **Speed-Limiter**: Dropdown mit Presets
- 🔨 **Notifications**: Toast-Benachrichtigungen

### 📋 Geplant (v2.0)

- User-Authentifizierung
- Cloud Saves
- Achievements
- Social Features
- Workshop/Mods
- macOS Support
- P2P Distribution

---

## Aktuelle Features im Detail

### Server (Port 3030)

**Admin Interface**: `http://localhost:3030/admin`

**Features:**
- App erstellen/bearbeiten/löschen
- Pfad-basierter File-Import
- Cover & Screenshots uploaden
- Filter & Suche
- Manifest-Generierung
- Deutsche UI

### Client

**Config**: `client/config.json`
```json
{
  "server_url": "http://localhost:3030",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

**Features:**
- Server Status Anzeige (grün/rot)
- Store mit allen Apps
- Library mit installierten Apps
- Downloads-Tab (in Entwicklung)
- Spiele starten (fixed!)
- Deutsche Datumsformate

---

## Bekannte Probleme

### Behoben in dieser Version:
- ✅ Launch-Problem mit relativen Pfaden
- ✅ Filter im Backend funktionierten nicht
- ✅ Bilder wurden beim Edit gelöscht
- ✅ Client zeigte keine Store-Einträge
- ✅ Port-Konflikt (8080 → 3030)

### Aktuell in Arbeit:
- 🔨 Download-Progress UI fehlt noch
- 🔨 Kontextmenü noch nicht implementiert
- 🔨 Speed-Anzeige nicht sichtbar

---

## Migration Guide

### Von Port 8080 zu 3030

**Server:**
- `server/config.json`: Port auf 3030 ändern

**Client:**
- `client/config.json`: URL auf `http://localhost:3030` ändern

### Absolute Pfade

Apps werden jetzt mit absoluten Pfaden gestartet. Keine Änderungen nötig - funktioniert automatisch!

---

**Letzte Aktualisierung**: 25.10.2025
**Version**: 1.0.0
**Build**: 13:55
