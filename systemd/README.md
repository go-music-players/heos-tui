# HeosTUI Systemd Service

This directory contains a systemd user service file for running HeosTUI as a background daemon with MPRIS support.

## What is Daemon Mode?

Daemon mode runs HeosTUI in the background without the TUI interface, providing:
- Always-on MPRIS D-Bus interface
- Desktop media controls (even when TUI is closed)
- Media key support (Play/Pause/Next)
- System tray/panel integration
- Automatic startup on login

## Installation

### 1. Install the Binary

First, ensure heostui is installed to a permanent location:

```bash
# Build the binary
cd /home/jeremy/anthropic/heostui
go build -o heostui

# Install to user bin (recommended)
mkdir -p ~/bin
cp heostui ~/bin/
export PATH="$HOME/bin:$PATH"  # Add to ~/.bashrc or ~/.zshrc

# OR install system-wide
sudo cp heostui /usr/local/bin/
```

### 2. Configure the Service File

Edit `heostui.service` and update the `ExecStart` line:

```ini
# Option 1: Use specific IP address
ExecStart=/usr/local/bin/heostui --daemon -ip 192.168.1.100

# Option 2: Use auto-discovery
ExecStart=/usr/local/bin/heostui --daemon --discover

# Option 3: Specify player ID
ExecStart=/usr/local/bin/heostui --daemon -ip 192.168.1.100 -player 1227816145
```

**Important:** Replace `/usr/local/bin/heostui` with the actual path to your heostui binary:
- If installed to `~/bin`, use `%h/bin/heostui` (systemd expands `%h` to home directory)
- If installed to `/usr/local/bin`, use `/usr/local/bin/heostui`

### 3. Install the Service

```bash
# Create systemd user directory if it doesn't exist
mkdir -p ~/.config/systemd/user

# Copy service file
cp systemd/heostui.service ~/.config/systemd/user/

# Reload systemd
systemctl --user daemon-reload
```

### 4. Start the Service

```bash
# Start the service now
systemctl --user start heostui

# Check status
systemctl --user status heostui

# View logs
journalctl --user -u heostui -f

# Enable auto-start on login
systemctl --user enable heostui
```

## Managing the Service

### Check Status
```bash
systemctl --user status heostui
```

### View Logs
```bash
# Follow logs in real-time
journalctl --user -u heostui -f

# View recent logs
journalctl --user -u heostui -n 50
```

### Stop the Service
```bash
systemctl --user stop heostui
```

### Restart the Service
```bash
systemctl --user restart heostui
```

### Disable Auto-Start
```bash
systemctl --user disable heostui
```

### Uninstall
```bash
systemctl --user stop heostui
systemctl --user disable heostui
rm ~/.config/systemd/user/heostui.service
systemctl --user daemon-reload
```

## Testing MPRIS Integration

After starting the daemon, test that MPRIS is working:

```bash
# Check if heostui is registered on D-Bus
dbus-send --session --print-reply --dest=org.freedesktop.DBus \
  /org/freedesktop/DBus org.freedesktop.DBus.ListNames | grep heostui

# Get current track info
dbus-send --session --print-reply \
  --dest=org.mpris.MediaPlayer2.heostui \
  /org/mpris/MediaPlayer2 \
  org.freedesktop.DBus.Properties.Get \
  string:org.mpris.MediaPlayer2.Player string:Metadata

# Test playback control
dbus-send --session --dest=org.mpris.MediaPlayer2.heostui \
  /org/mpris/MediaPlayer2 org.mpris.MediaPlayer2.Player.PlayPause
```

Or use the provided test script:
```bash
cd /home/jeremy/anthropic/heostui
./test-mpris.sh
```

## Using TUI Alongside Daemon

You can run the TUI interface while the daemon is running:

```bash
# Daemon provides MPRIS in background
systemctl --user start heostui

# TUI provides interactive control (in another terminal)
heostui -ip 10.0.0.82
```

**Note:** Both will control the same HEOS device, but they maintain separate MPRIS interfaces. For best results, only run one instance at a time.

## Alternative: tmux/screen

If you don't want to use systemd, you can run heostui in a tmux or screen session:

### Using tmux
```bash
# Start detached tmux session
tmux new-session -d -s heostui 'heostui -ip 10.0.0.82'

# Attach to view TUI
tmux attach -t heostui

# Detach: Press Ctrl+B, then D
```

### Using screen
```bash
# Start detached screen session
screen -dmS heostui heostui -ip 10.0.0.82

# Attach to view TUI
screen -r heostui

# Detach: Press Ctrl+A, then D
```

## Troubleshooting

### Service fails to start
```bash
# Check logs for errors
journalctl --user -u heostui -n 50

# Common issues:
# - Wrong IP address → Update ExecStart in service file
# - Binary not found → Check path in ExecStart
# - HEOS device offline → Ensure device is powered on and connected
```

### MPRIS not working
```bash
# Verify service is running
systemctl --user status heostui

# Check D-Bus registration
dbus-send --session --print-reply --dest=org.freedesktop.DBus \
  /org/freedesktop/DBus org.freedesktop.DBus.ListNames | grep heostui

# If not registered, check logs
journalctl --user -u heostui
```

### Auto-discovery not working
```bash
# Use explicit IP address instead
# Edit ~/.config/systemd/user/heostui.service
ExecStart=/usr/local/bin/heostui --daemon -ip 192.168.1.100

# Reload and restart
systemctl --user daemon-reload
systemctl --user restart heostui
```

## Security Notes

The service file includes commented-out security hardening options:
- `ProtectSystem=strict` - Makes system directories read-only
- `ProtectHome=read-only` - Makes home directory read-only
- `NoNewPrivileges=true` - Prevents privilege escalation

These are disabled by default for compatibility. Enable them if you want additional security.
