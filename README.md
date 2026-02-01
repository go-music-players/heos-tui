# HeosTUI

A terminal-based audio controller for HEOS-enabled devices (Denon, Marantz receivers).

Control music playback on your HEOS device through a keyboard-driven interface.

## Features

- Beautiful TUI interface with real-time updates
- Control playback on your HEOS receiver
- **Auto-discovery** of HEOS devices on your network
- Command line configuration (no need to edit code)
- Full keyboard navigation
- Display current song, artist, album, and station information
- Volume control, play/pause, next track
- **MPRIS D-Bus interface** - Integrates with Cosmic OS panel, GNOME, KDE, and other desktop environments
- Media key support through MPRIS
- System tray/panel media controls

## Compatibility

HeosTUI works with any music service supported by your HEOS device. It has been tested with:
- Pandora

Other HEOS music services should work but have not been tested yet.

## Installation

The binary has been installed to `~/bin/heostui`

To run it:

```bash
~/bin/heostui
```

Or add `~/bin` to your PATH by adding this to your `~/.bashrc` or `~/.zshrc`:

```bash
export PATH="$HOME/bin:$PATH"
```

Then you can run it simply with:

```bash
heostui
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

### MPRIS Integration

HeosTUI implements the MPRIS (Media Player Remote Interfacing Specification) D-Bus interface, which allows it to integrate with desktop environments like:

- **Cosmic OS** - Media controls in the system panel
- **GNOME** - Media controls in the top bar and notification area
- **KDE Plasma** - Media player widget and system tray
- **i3/Sway** - Via status bar modules like i3status-rust, waybar
- **Media keys** - Keyboard play/pause/next keys work automatically

When you start heostui, it automatically registers as `org.mpris.MediaPlayer2.heostui` on the D-Bus session bus. Your desktop environment will detect it and show media controls.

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

- HEOS-enabled device (Denon, Marantz, or other HEOS-compatible device) on the same network
- A music service configured on your HEOS device
- Go 1.22 or later (only for building from source)

## Building from Source

If you want to modify the code or build from source:

```bash
cd ~/anthropic/heostui
go build -o heostui

# If heostui is running, quit it first (press 'q')
cp heostui ~/bin/
```

## Project Structure

- `main.go` - TUI interface and application logic
- `heos.go` - HEOS API client library
- `mpris.go` - MPRIS D-Bus interface implementation
- `go.mod` - Go module dependencies
- `test-mpris.sh` - MPRIS testing script

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework (MIT)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling (MIT)
- [godbus](https://github.com/godbus/dbus) - D-Bus library for MPRIS (BSD-2-Clause)

## License

MIT License - see [LICENSE](LICENSE) file for details.

Copyright (c) 2026 Jeremy Stashluk
