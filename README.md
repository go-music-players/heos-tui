# HeosTUI

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-blue.svg)](https://github.com/stashluk/heostui)

A cross-platform terminal-based audio controller for HEOS-enabled devices (Denon, Marantz receivers).

Control music playback on your HEOS device through a keyboard-driven TUI interface with optional desktop integration (MPRIS on Linux).

## Table of Contents

- [Platform Support](#platform-support)
- [Features](#features)
- [Compatibility](#compatibility)
- [Installation](#installation)
- [Usage](#usage)
- [Daemon Mode](#daemon-mode)
- [Desktop Notifications](#desktop-notifications-linux)
- [Controls](#controls)
- [MPRIS Integration](#mpris-integration)
- [Architecture](#architecture)
- [Contributing](#contributing)
- [License](#license)

## Platform Support

HeosTUI works on **Linux, macOS, and Windows**.

| Feature | Linux | macOS | Windows |
|---------|:-----:|:-----:|:-------:|
| **TUI Interface** | ✅ | ✅ | ✅ |
| **HEOS Control** | ✅ | ✅ | ✅ |
| **Auto-Discovery** | ✅ | ✅ | ✅ |
| **All Music Services** | ✅ | ✅ | ✅ |
| **MPRIS Desktop Integration** | ✅ | ❌ | ❌ |
| **Media Keys** | ✅ | ❌ | ❌ |
| **Track Change Notifications** | ✅ | ❌ | ❌ |
| **HTTP API** | ⏳ | ⏳ | ⏳ |
| **MQTT Bridge** | ⏳ | ⏳ | ⏳ |

**Notes:**
- **MPRIS** (Media Player Remote Interfacing Specification) is Linux-specific and requires D-Bus
- **Notifications** use D-Bus org.freedesktop.Notifications (Linux-specific)
- macOS and Windows get full TUI functionality with keyboard control
- HTTP API and MQTT support (coming soon) will work on all platforms
- Future: Native media integration planned for macOS (Now Playing API) and Windows (SMTC)

## Features

- Beautiful TUI interface with real-time updates
- Control playback on your HEOS receiver
- **Auto-discovery** of HEOS devices on your network
- Command line configuration (no need to edit code)
- Full keyboard navigation
- Display current song, artist, album, and station information
- Volume control, play/pause, next track
- **MPRIS D-Bus interface** (Linux) - Integrates with Cosmic OS panel, GNOME, KDE, and other desktop environments
- Media key support through MPRIS (Linux)
- System tray/panel media controls (Linux)
- **Desktop notifications** (Linux) - Track change notifications with song/artist/album info

## Compatibility

HeosTUI works with any music service supported by your HEOS device. It has been tested with:
- Pandora

Other HEOS music services should work but have not been tested yet.

## Installation

### Pre-built Binaries (Easiest)

Download the latest release for your platform from the [releases page](https://github.com/stashluk/heostui/releases/latest).

**Linux:**
```bash
# Download and extract (replace VERSION and ARCH as needed)
wget https://github.com/stashluk/heostui/releases/download/v1.0.0/heostui_1.0.0_Linux_x86_64.tar.gz
tar -xzf heostui_1.0.0_Linux_x86_64.tar.gz
sudo install -m 755 heostui /usr/local/bin/
```

**macOS:**
```bash
# Intel Mac
wget https://github.com/stashluk/heostui/releases/download/v1.0.0/heostui_1.0.0_Darwin_x86_64.tar.gz
tar -xzf heostui_1.0.0_Darwin_x86_64.tar.gz
sudo mv heostui /usr/local/bin/

# Apple Silicon (M1/M2)
wget https://github.com/stashluk/heostui/releases/download/v1.0.0/heostui_1.0.0_Darwin_arm64.tar.gz
tar -xzf heostui_1.0.0_Darwin_arm64.tar.gz
sudo mv heostui /usr/local/bin/
```

**Windows:**
1. Download the `.zip` file for your architecture from [releases](https://github.com/stashluk/heostui/releases/latest)
2. Extract the archive
3. Add `heostui.exe` to your PATH

### From Source - Interactive Installer (Recommended)

**Interactive installer (Linux, macOS, Windows):**
```bash
git clone https://github.com/stashluk/heostui.git
cd heostui
go run cmd/installer/main.go
```

The installer will:
- ✅ Build the binary for your platform
- ✅ Install to your choice of directory
- ✅ Configure HEOS device (IP or auto-discovery)
- ✅ Optionally install systemd service for auto-start (Linux)
- ✅ Set up notifications (Linux)
- ✅ Verify PATH configuration

**Non-interactive installation:**
```bash
# Quick install with defaults
go run cmd/installer/main.go -y

# Install to specific directory
go run cmd/installer/main.go --dir ~/.local/bin -y

# Install with systemd service (Linux)
go run cmd/installer/main.go --systemd --ip 192.168.1.100 --notifications
```

### Using Make

**User installation (recommended):**
```bash
make install-user
```
Installs to `~/.local/bin` (no sudo required)

**System-wide installation:**
```bash
make install
```
Installs to `/usr/local/bin` (requires sudo)

**With systemd service:**
```bash
# Auto-discovery
make install-systemd

# Specific IP
make install-systemd HEOS_IP=192.168.1.100
```

**Uninstall:**
```bash
make uninstall-user        # Remove from ~/.local/bin
make uninstall-systemd     # Remove systemd service
```

### Manual Installation

**Build from source:**
```bash
git clone https://github.com/stashluk/heostui.git
cd heostui
go build -o heostui
```

**Install manually:**
```bash
# System-wide (Linux/macOS)
sudo cp heostui /usr/local/bin/

# User directory (Linux/macOS)
mkdir -p ~/.local/bin
cp heostui ~/.local/bin/
export PATH="$HOME/.local/bin:$PATH"  # Add to ~/.bashrc or ~/.zshrc

# Windows
# Copy heostui.exe to a directory in your PATH (e.g., C:\Program Files\heostui)
```

### Cross-Platform Builds

```bash
# Using make
make build-all

# Or manually
GOOS=linux GOARCH=amd64 go build -o heostui-linux
GOOS=darwin GOARCH=amd64 go build -o heostui-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o heostui-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o heostui.exe
```

### Quick Start

```bash
# Auto-discover your HEOS device
heostui --discover

# Or specify IP address directly
heostui -ip 192.168.1.100
```

## Usage

### Quick Start - Auto Discovery

The easiest way to start is with auto-discovery:

```bash
heostui --discover
```

This will automatically find your HEOS device on the network and connect to it.

### Manual Configuration

If you know your HEOS device's IP address:

```bash
# Basic usage
heostui -ip 10.0.0.82

# Specify a specific player ID
heostui -ip 10.0.0.82 -player 1227816145

# Custom port (default is 1255)
heostui -ip 10.0.0.82 -port 1255
```

### Command Line Options

```
  -d, -discover       Auto-discover HEOS devices on the network
  -i, -ip <address>   HEOS device IP address
  -p, -port <port>    HEOS port (default: 1255)
  -player <id>        HEOS player ID (auto-detected if not specified)
  --daemon            Run as background daemon (no TUI)
  --notifications     Enable desktop notifications (Linux only)
  --mpris             Enable MPRIS D-Bus interface (default: true, Linux only)
  --api               Enable REST HTTP API (coming soon)
  --mqtt              Enable MQTT bridge (coming soon)
```

### Examples

```bash
# Auto-discover and connect
heostui -d

# Connect to specific IP (auto-detect player)
heostui -ip 192.168.1.100

# Connect to specific IP and player
heostui -ip 192.168.1.100 -player 1227816145

# Use shorthand flags
heostui -i 192.168.1.100 -p 1255
```

### Finding Your HEOS IP Address

If you don't know your HEOS device's IP address:

1. Use the auto-discovery feature: `heostui -d`
2. Check your router's DHCP client list
3. Use the HEOS app on your phone (Settings → My Devices)

## Daemon Mode

HeosTUI can run as a background daemon, providing MPRIS integration without displaying the TUI interface. This is useful for:

- **Always-on media controls** - Desktop panel controls work even when TUI is closed
- **Background operation** - Control playback via keyboard shortcuts only
- **Systemd integration** - Auto-start on login
- **Minimal resource usage** - No terminal or UI overhead

### Running in Daemon Mode

```bash
# Run as daemon with specific IP
heostui --daemon -ip 10.0.0.82

# Run as daemon with auto-discovery
heostui --daemon --discover
```

The daemon will register the MPRIS interface and poll for playback state updates every 5 seconds. Press Ctrl+C to stop.

### Systemd Service (Auto-start)

To run HeosTUI automatically on login:

1. **Install the service file:**
   ```bash
   mkdir -p ~/.config/systemd/user
   cp systemd/heostui.service ~/.config/systemd/user/
   ```

2. **Edit the service file** to set your HEOS IP address:
   ```bash
   nano ~/.config/systemd/user/heostui.service
   # Update the ExecStart line with your IP address
   ```

3. **Enable and start:**
   ```bash
   systemctl --user daemon-reload
   systemctl --user enable --now heostui
   ```

4. **Check status:**
   ```bash
   systemctl --user status heostui
   journalctl --user -u heostui -f
   ```

See [systemd/README.md](systemd/README.md) for detailed installation instructions and troubleshooting.

### Alternative: tmux/screen

For persistent sessions without systemd:

**Using tmux:**
```bash
# Start detached session
tmux new-session -d -s heostui 'heostui -ip 10.0.0.82'

# Attach to view TUI
tmux attach -t heostui

# Detach: Ctrl+B, then D
```

**Using screen:**
```bash
# Start detached session
screen -dmS heostui heostui -ip 10.0.0.82

# Attach to view TUI
screen -r heostui

# Detach: Ctrl+A, then D
```

## Desktop Notifications (Linux)

HeosTUI can show desktop notifications when the track changes. Enable with the `--notifications` flag:

```bash
# TUI with notifications
heostui -ip 10.0.0.82 --notifications

# Daemon mode with notifications
heostui --daemon -ip 10.0.0.82 --notifications
```

**Notification Content:**
- Song title as the main heading
- Artist and album information
- Replaces previous notification (doesn't clutter notification area)
- 5-second display timeout
- Only shows when track actually changes

**Example:**
```
┌─────────────────────────────────┐
│ ♪ Song Title                    │
│ Artist Name                     │
│ Album Name                      │
└─────────────────────────────────┘
```

**Requirements:**
- Linux with D-Bus
- Desktop notification daemon (present in GNOME, KDE, Cosmic, etc.)
- Not available on macOS or Windows (D-Bus is Linux-specific)

## Controls

| Key | Action |
|-----|--------|
| Space / p | Play/Pause |
| n | Next track |
| s | Stop |
| + / = | Thumbs up* |
| - | Thumbs down* |
| ↑ / k | Volume up |
| ↓ / j | Volume down |
| r | Refresh now playing info |
| q | Quit |

*Thumbs up/down commands are service-specific (e.g., Pandora). Other services may not support this feature.

## How It Works

HeosTUI connects directly to your HEOS-enabled device via the HEOS CLI protocol on port 1255. It sends commands to control whatever music service is currently playing on HEOS and displays the currently playing media information.

The interface refreshes automatically every 5 seconds to show the current song.

HeosTUI is service-agnostic - it works with any music service supported by HEOS. Simply start playing music on your HEOS device (via the HEOS app or directly), then launch HeosTUI to control it.

### MPRIS Integration (Linux Only)

HeosTUI implements the MPRIS (Media Player Remote Interfacing Specification) D-Bus interface on Linux, which allows it to integrate with desktop environments like:

- **Cosmic OS** - Media controls in the system panel
- **GNOME** - Media controls in the top bar and notification area
- **KDE Plasma** - Media player widget and system tray
- **i3/Sway** - Via status bar modules like i3status-rust, waybar
- **Media keys** - Keyboard play/pause/next keys work automatically

When you start heostui on Linux, it automatically registers as `org.mpris.MediaPlayer2.heostui` on the D-Bus session bus. Your desktop environment will detect it and show media controls.

**Note:** On macOS and Windows, MPRIS is not available (D-Bus is Linux-specific). The TUI works perfectly on all platforms, and network control protocols (HTTP API, MQTT) will work cross-platform when implemented.

#### Testing MPRIS

To verify MPRIS is working, run the test script:

```bash
cd ~/anthropic/heostui
./test-mpris.sh
```

Or manually test with D-Bus commands:

```bash
# Check if registered
dbus-send --session --print-reply --dest=org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus.ListNames | grep heostui

# Get current track info
dbus-send --session --print-reply --dest=org.mpris.MediaPlayer2.heostui /org/mpris/MediaPlayer2 org.freedesktop.DBus.Properties.Get string:org.mpris.MediaPlayer2.Player string:Metadata

# Control playback
dbus-send --session --dest=org.mpris.MediaPlayer2.heostui /org/mpris/MediaPlayer2 org.mpris.MediaPlayer2.Player.PlayPause
dbus-send --session --dest=org.mpris.MediaPlayer2.heostui /org/mpris/MediaPlayer2 org.mpris.MediaPlayer2.Player.Next
```

## Requirements

- **HEOS-enabled device** (Denon, Marantz, or other HEOS-compatible device) on the same network
- **Music service** configured on your HEOS device (Pandora, Spotify, etc.)
- **Go 1.22+** (for building from source)
- **Operating System**: Linux, macOS, or Windows
  - MPRIS desktop integration requires Linux with D-Bus

## Architecture

HeosTUI uses a modular architecture with clear separation of concerns:

### Core Components

- **`main.go`** - TUI interface and application logic using Bubble Tea
- **`heos.go`** - HEOS CLI protocol client (TCP connection to port 1255)
- **`mpris.go`** - MPRIS D-Bus interface for desktop integration
- **`service.go`** - Service abstraction layer for pluggable music services
- **`pandora.go`** - Pandora-specific features (thumbs up/down)

### Service Layer

The service abstraction allows different music services to have different capabilities:

```go
type Service interface {
    Name() string
    SupportsFeature(feature ServiceFeature) bool
    ThumbsUp(heos *HeosClient) error
    ThumbsDown(heos *HeosClient) error
}
```

This makes it easy to add support for other services (Spotify, TuneIn, etc.) with their specific features.

### HEOS Protocol

HeosTUI communicates with HEOS devices using the HEOS CLI protocol over TCP:
- Commands: `heos://player/play_next?pid=<player_id>`
- Responses: JSON with command status and payload
- Connection: TCP socket to `<device_ip>:1255`

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework (MIT)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling (MIT)
- [godbus](https://github.com/godbus/dbus) - D-Bus library for MPRIS (BSD-2-Clause)

## Contributing

Contributions are welcome! Here are some ways you can help:

- **Test with other services** - Try HeosTUI with Spotify, TuneIn, Amazon Music, etc. and report compatibility
- **Add service implementations** - Create service files for other music services (see `pandora.go` as example)
- **Report bugs** - Open issues for any problems you encounter
- **Improve documentation** - Help make the README and code comments clearer
- **Add features** - Browse/search functionality, playlist support, favorites, etc.

### Adding a New Service

1. Create a new file `yourservice.go`
2. Implement the `Service` interface
3. Update `DetectService()` in `service.go` to recognize your service
4. Test and submit a PR

## License

MIT License - see [LICENSE](LICENSE) file for details.

Copyright (c) 2026 Jeremy Stashluk
