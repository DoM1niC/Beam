# Beam Client Konfiguration

## config.json

Der Beam Client sucht nach der Konfigurationsdatei in folgender Reihenfolge:

1. **Aktuelles Verzeichnis**: `./config.json` (neben beam-client.exe)
2. **Home Verzeichnis**: `~/.beam/config.json`

## Konfigurationsoptionen

```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

### Parameter

| Parameter | Typ | Beschreibung | Standard |
|-----------|-----|--------------|----------|
| `server_url` | string | URL des Beam Servers | `http://localhost:8080` |
| `install_path` | string | Pfad für installierte Apps | `./BeamApps` |
| `auto_update` | boolean | Automatische Update-Prüfung | `true` |
| `update_interval` | number | Prüfintervall in Sekunden | `3600` (1 Stunde) |

## Beispiele

### Lokaler Server (Standard)
```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

### Remote Server (LAN)
```json
{
  "server_url": "http://192.168.1.100:8080",
  "install_path": "D:\\Games\\BeamApps",
  "auto_update": true,
  "update_interval": 1800
}
```

### Internet Server (mit Domain)
```json
{
  "server_url": "https://beam.example.com",
  "install_path": "/home/user/BeamApps",
  "auto_update": false,
  "update_interval": 7200
}
```

## Tipps

- **Windows Pfade**: Nutze doppelte Backslashes `\\` oder Forward Slashes `/`
  - `C:\\Games\\BeamApps` ✅
  - `C:/Games/BeamApps` ✅

- **Linux Pfade**: Nutze absolute oder relative Pfade
  - `/home/user/BeamApps` ✅
  - `./BeamApps` ✅

- **Server URL**: Immer mit `http://` oder `https://` beginnen
  - `http://localhost:8080` ✅
  - `localhost:8080` ❌

## Erste Schritte

1. **config.json erstellen** neben beam-client.exe
2. **Server-URL anpassen** wenn Server nicht auf localhost läuft
3. **Install-Pfad anpassen** wenn gewünscht
4. **Client starten**: `beam-client.exe`

Der Client erstellt die config.json automatisch mit Standardwerten, wenn sie nicht existiert.
