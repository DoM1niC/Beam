# Beam Usage Guide

## Overview

Beam is a game distribution platform similar to Steam or Epic Games Launcher. This guide covers how to use both the server (admin) and client (launcher) components.

## Server / Admin Interface

### Accessing the Admin Panel

1. Start the server:
```bash
cd server
./beam-server  # or beam-server.exe on Windows
```

2. Open browser: http://localhost:8080/admin

### Adding a Game/App

1. Click **"Add New App"** button
2. Fill in the required information:
   - **Name**: Display name of the game/app
   - **Version**: Current version (e.g., 1.0.0)
   - **Type**: Game or Application
   - **Executable Path**: The .exe file to launch (e.g., "game.exe")
   - **Developer**: Developer name
   - **Publisher**: Publisher name
   - **Description**: Description of the game/app
   - **Tags**: Comma-separated tags (e.g., "action, fps, multiplayer")
   - **Cover Image**: Main promotional image
   - **Screenshots**: Additional screenshots
   - **Featured**: Check to feature on homepage

3. Click **"Save App"**

### Uploading Game Files

After creating an app:

1. Click the **"Files"** button on the app card
2. Click **"Select Folder"** and choose your game directory
3. Click **"Upload Files"**
4. Wait for upload to complete
5. Click **"Manifest"** button to regenerate the file manifest

**Important**: The manifest contains file hashes for delta sync. Regenerate it after uploading or modifying files.

### Managing Apps

#### Edit App
- Click **"Edit"** button
- Modify information
- Click **"Save"**

#### Update Game Version
1. Edit the app and change version number
2. Upload new/modified files
3. Click **"Regenerate Manifest"**
4. Clients will automatically detect the update

#### Delete App
- Click **"Delete"** button
- Confirm deletion
- This removes the app and all its files

### Filtering Apps

Use the filter bar to find apps:
- **Search**: Search by name or description
- **Type**: Filter by Games or Applications
- **Sort By**: Sort by name, release date, update date, or size
- **Featured/New/Updated**: Quick filters

## Client / Launcher

### First Launch

1. Start the client:
```bash
cd client
./beam-client  # or beam-client.exe on Windows
```

2. The client will create a config file at `~/.beam/config.json`
3. Default install location: `./BeamApps`

### Browse Store

The Store tab shows all available apps from the server:

- **Search**: Type in the search bar
- **Filter by Type**: Select "Games" or "Applications"
- **Quick Filters**:
  - Featured: Show featured apps
  - New Releases: Recently released apps
  - Recently Updated: Recently updated apps

### Install a Game/App

1. Click on an app card to view details
2. Review information, screenshots, and system requirements
3. Click **"Install"** button
4. Switch to **Downloads** tab to monitor progress
5. Once complete, find the app in **Library** tab

### Playing Games

From the Library tab:

1. Find your installed game
2. Click **"Play"** button
3. The game launches in a separate process

### Updating Games

Updates are detected automatically:

**Manual Update Check:**
- Click the refresh icon in the header
- Or view app details and click **"Update"** button

**Automatic Updates:**
- Configured in settings (default: check every hour)
- Updates download in background

### Managing Installed Apps

#### Verify Files
If a game is corrupted or has issues:

1. Open app details
2. Click **"Verify Files"**
3. Client will check all files and re-download corrupted ones

#### Create Shortcut
To add a desktop shortcut:

1. Open app details
2. Click **"Create Shortcut"**
3. Shortcut appears on desktop

#### Uninstall
1. Open app details
2. Click **"Uninstall"**
3. Confirm removal

### Library Organization

The Library tab shows:
- All installed apps
- Version numbers
- Quick launch buttons

Apps are stored in:
```
BeamApps/
├── app-id-1/
│   ├── manifest.json    # Local app metadata
│   ├── files/           # Game files
│   └── cache/           # Cached images
├── app-id-2/
└── ...
```

### Download Management

The Downloads tab shows:
- Active downloads
- Progress bars
- File count and data transferred
- Download speed

Multiple downloads can run simultaneously.

## Delta Sync System

Beam only downloads changed files when updating:

### How It Works

1. **Client** checks local file hashes
2. **Server** provides list of current file hashes
3. **Client** compares and downloads only changed files
4. **Verification** ensures file integrity

### Benefits
- Faster updates (only download what changed)
- Bandwidth efficient
- Reliable with hash-based verification

### Force Verification

If you suspect file corruption:
1. Open app details
2. Click **"Verify Files"**
3. All files are checked and repaired if needed

## Offline Mode

Beam supports offline operation:

- **Cached Metadata**: App info stored locally
- **Cached Images**: Cover art and screenshots cached
- **Play Offline**: Launch installed games without internet
- **Auto-Sync**: Metadata updates when connection returns

## Configuration

### Client Settings

Edit `~/.beam/config.json`:

```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

**Options:**
- `server_url`: Server address
- `install_path`: Where to install apps
- `auto_update`: Enable automatic update checks
- `update_interval`: Seconds between update checks

### Server Settings

Edit `server/config.json`:

```json
{
  "port": 8080,
  "storage_path": "./storage",
  "uploads_path": "./uploads",
  "database": "./beam.db",
  "host": "0.0.0.0"
}
```

## Best Practices

### For Server Admins

1. **Regular Backups**: Backup `beam.db` and `storage/` directory
2. **Version Consistency**: Use semantic versioning (1.0.0, 1.1.0, etc.)
3. **Test Updates**: Test games before publishing updates
4. **Clear Descriptions**: Provide detailed app descriptions
5. **Quality Images**: Use high-quality cover images and screenshots
6. **Proper Tags**: Tag apps appropriately for better discovery
7. **Regenerate Manifests**: Always regenerate after file changes

### For Users

1. **Regular Updates**: Keep apps updated
2. **Verify After Issues**: Run verification if games crash
3. **Adequate Space**: Ensure sufficient disk space
4. **Backup Saves**: Backup game save files separately
5. **Report Issues**: Report problems to server admin

## Keyboard Shortcuts

### Client
- `Ctrl+F`: Focus search
- `Ctrl+R`: Refresh / Check updates
- `Ctrl+1`: Switch to Store
- `Ctrl+2`: Switch to Library
- `Ctrl+3`: Switch to Downloads

## API Usage

For advanced users, the REST API is available:

### Get All Apps
```bash
curl http://localhost:8080/api/apps
```

### Get App Details
```bash
curl http://localhost:8080/api/apps/{app-id}
```

### Get File Manifest
```bash
curl http://localhost:8080/api/apps/{app-id}/manifest
```

### Download File
```bash
curl http://localhost:8080/api/apps/{app-id}/download/{filepath}
```

See [API.md](API.md) for complete API documentation.

## Troubleshooting

### Games Won't Launch

1. Verify executable path is correct in app metadata
2. Check file permissions (Linux: `chmod +x`)
3. Verify all files with "Verify Files" button
4. Check game logs in game directory

### Download Stuck

1. Check internet connection
2. Restart download by uninstalling and reinstalling
3. Check server is running
4. Check firewall settings

### Update Not Detected

1. Click refresh button in header
2. Check server has newer version
3. Verify server manifest was regenerated
4. Check client config has correct server URL

### High Disk Usage

BeamApps stores all installed games:
- Uninstall unused games
- Change `install_path` to drive with more space
- Use external storage for large libraries

## Support

- GitHub Issues: Report bugs and request features
- Documentation: README.md, INSTALL.md
- Server Logs: Check server console for errors
- Client Logs: Check client console (if run from terminal)
