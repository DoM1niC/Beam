# Beam Installation Guide

## Prerequisites

### All Platforms
- Go 1.21 or higher
- GCC/MinGW (for CGO - required by SQLite and webview)

### Windows
- MinGW-w64 (for CGO support)
- WebView2 Runtime (usually pre-installed on Windows 10/11)

### Linux
- GCC
- GTK3 development libraries
- WebKitGTK development libraries

#### Ubuntu/Debian
```bash
sudo apt-get install build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
```

#### Fedora/RHEL
```bash
sudo dnf install gcc gtk3-devel webkit2gtk3-devel
```

#### Arch Linux
```bash
sudo pacman -S gcc gtk3 webkit2gtk
```

## Installation Steps

### 1. Clone Repository
```bash
git clone <repository-url>
cd Beam
```

### 2. Install Dependencies
```bash
go mod download
```

### 3. Build

#### Windows
```bash
build.bat
```

#### Linux/Mac
```bash
chmod +x build.sh
./build.sh
```

### 4. Run Server

#### Windows
```bash
cd server
beam-server.exe
```

#### Linux/Mac
```bash
cd server
./beam-server
```

The server will start on http://localhost:8080
- Admin Interface: http://localhost:8080/admin
- API: http://localhost:8080/api

### 5. Run Client

Open a new terminal:

#### Windows
```bash
cd client
beam-client.exe
```

#### Linux/Mac
```bash
cd client
./beam-client
```

## Configuration

### Server Configuration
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

### Client Configuration
The client creates `~/.beam/config.json` on first run:
```json
{
  "server_url": "http://localhost:8080",
  "install_path": "./BeamApps",
  "auto_update": true,
  "update_interval": 3600
}
```

## First Steps

1. **Start the Server**
   - Navigate to http://localhost:8080/admin
   - Add your first app/game

2. **Upload Game Files**
   - Click "Add New App"
   - Fill in metadata (name, version, executable path, etc.)
   - Upload cover image and screenshots
   - Click "Files" to upload game folder
   - Click "Regenerate Manifest" after upload

3. **Use the Client**
   - Launch the Beam client
   - Browse the store
   - Install and play games!

## Troubleshooting

### Server Issues

**Port already in use:**
```bash
# Change port in server/config.json
```

**Database errors:**
```bash
# Delete and recreate database
rm server/beam.db
# Restart server
```

### Client Issues

**WebView not loading:**
- Windows: Install WebView2 Runtime
- Linux: Install webkit2gtk package

**Connection refused:**
- Ensure server is running
- Check `server_url` in `~/.beam/config.json`

**Build errors on Linux:**
```bash
# Install required development libraries
sudo apt-get install build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
```

### CGO Issues

**Windows:**
```bash
# Install MinGW-w64
# Add to PATH: C:\mingw64\bin
set CGO_ENABLED=1
```

**Linux:**
```bash
export CGO_ENABLED=1
```

## Network Configuration

### Running on LAN

1. Edit `server/config.json`:
```json
{
  "host": "0.0.0.0",
  "port": 8080
}
```

2. Get server IP address:
```bash
# Windows
ipconfig

# Linux
ip addr show
```

3. Update client config `~/.beam/config.json`:
```json
{
  "server_url": "http://192.168.x.x:8080"
}
```

4. Configure firewall:
```bash
# Windows
netsh advfirewall firewall add rule name="Beam Server" dir=in action=allow protocol=TCP localport=8080

# Linux (UFW)
sudo ufw allow 8080/tcp
```

## Production Deployment

### Using Reverse Proxy (Nginx)

```nginx
server {
    listen 80;
    server_name beam.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Using HTTPS

1. Get SSL certificate (Let's Encrypt)
2. Update Nginx config:
```nginx
server {
    listen 443 ssl;
    server_name beam.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8080;
    }
}
```

3. Update client config:
```json
{
  "server_url": "https://beam.example.com"
}
```

## Support

For issues and questions:
- GitHub Issues: <repository-url>/issues
- Documentation: See README.md
