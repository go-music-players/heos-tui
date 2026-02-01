# Operating System Portability Analysis

Analysis of HeosTUI's architecture for cross-platform support (Linux, macOS, Windows).

## Current Status

### Platform Support Matrix

| Component | Linux | macOS | Windows | Notes |
|-----------|-------|-------|---------|-------|
| **HEOS Client** | ✅ Yes | ✅ Yes | ✅ Yes | Pure TCP/IP, fully portable |
| **TUI Interface** | ✅ Yes | ✅ Yes | ✅ Yes | Bubble Tea is cross-platform |
| **Service Layer** | ✅ Yes | ✅ Yes | ✅ Yes | Pure Go, platform independent |
| **MPRIS** | ✅ Yes | ❌ No | ❌ No | D-Bus Linux-only |
| **D-Bus Notifications** | ✅ Yes | ❌ No | ❌ No | D-Bus Linux-only |
| **HTTP API** | ✅ Yes | ✅ Yes | ✅ Yes | net/http is cross-platform |
| **MQTT** | ✅ Yes | ✅ Yes | ✅ Yes | MQTT client is cross-platform |

**Current Blocking Issue:** D-Bus dependency prevents compilation on macOS/Windows

---

## Platform-Specific Media Control APIs

### Linux
**D-Bus / MPRIS2**
- Standard: org.mpris.MediaPlayer2
- Used by: GNOME, KDE, Cosmic, i3, Sway
- Library: github.com/godbus/dbus
- Coverage: ~95% of Linux desktops

### macOS
**Now Playing API (macOS 10.12.2+)**
- Framework: MediaPlayer.framework
- Language: Objective-C/Swift
- Go Integration: cgo required
- Coverage: Native macOS integration

**Alternative: AppleScript**
- Control iTunes/Music app
- Scriptable via `osascript`
- No cgo required

### Windows
**Windows Media Control (Windows 10+)**
- API: Windows.Media.Control
- Language: C++/WinRT
- Go Integration: cgo or COM required
- Coverage: Windows 10/11

**Alternative: System Media Transport Controls**
- API: Windows.Media
- Requires app registration
- More complex integration

---

## Architecture Options

### Option 1: D-Bus Only (Current)

```
heostui/
  ├── heos.go         ✅ Cross-platform
  ├── main.go         ✅ Cross-platform (TUI)
  ├── mpris.go        ❌ Linux-only (D-Bus)
  ├── service.go      ✅ Cross-platform
  └── daemon.go       ⚠️ Requires at least one protocol
```

**Pros:**
- Simple, focused on Linux users
- Clean implementation
- No build complexity

**Cons:**
- Cannot build on macOS/Windows
- Limits user base
- TUI works but no desktop integration

---

### Option 2: Build Tags (Conditional Compilation)

```
heostui/
  ├── heos.go                  ✅ Cross-platform
  ├── main.go                  ✅ Cross-platform
  ├── mpris_linux.go           // +build linux
  ├── nowplaying_darwin.go     // +build darwin
  ├── mediacontrol_windows.go  // +build windows
  ├── mediacontrol_stub.go     // +build !linux,!darwin,!windows
  └── protocols.go             ✅ Cross-platform (interface)
```

**Example:**
```go
// mpris_linux.go
//go:build linux

package main

import "github.com/godbus/dbus/v5"

type MPRISProtocol struct {
    // D-Bus implementation
}

func (m *MPRISProtocol) Start() error {
    // Linux-specific D-Bus code
}
```

```go
// nowplaying_darwin.go
//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework MediaPlayer -framework Foundation
#import <MediaPlayer/MediaPlayer.h>
*/
import "C"

type NowPlayingProtocol struct {
    // macOS MediaPlayer implementation
}
```

```go
// mediacontrol_stub.go
//go:build !linux && !darwin && !windows

package main

// Stub implementation for unsupported platforms
type MediaControlProtocol struct{}

func (m *MediaControlProtocol) Start() error {
    return fmt.Errorf("media control not supported on this platform")
}
```

**Pros:**
- ✅ Builds on all platforms
- ✅ Native integration on each OS
- ✅ TUI works everywhere
- ✅ Desktop integration where available

**Cons:**
- Complex build process (cgo for macOS/Windows)
- Platform-specific code maintenance
- Testing requires multiple OSes

---

### Option 3: Protocol Abstraction + Stub

```
heostui/
  ├── heos.go          ✅ Cross-platform
  ├── main.go          ✅ Cross-platform
  ├── protocols.go     ✅ Cross-platform (interface)
  ├── protocol_mpris.go      // Linux: Real implementation
  ├── protocol_mpris_stub.go // macOS/Win: No-op stub
  └── daemon.go        ✅ Works with or without protocols
```

**Example:**
```go
// protocol_mpris.go
//go:build linux

func NewMediaProtocol(heos *HeosClient) (Protocol, error) {
    return NewMPRISServer(heos)
}
```

```go
// protocol_mpris_stub.go
//go:build !linux

func NewMediaProtocol(heos *HeosClient) (Protocol, error) {
    return nil, fmt.Errorf("MPRIS not available on this platform")
}
```

**Main.go:**
```go
// Try to register platform-specific media protocol
if config.EnableMPRIS {
    if proto, err := NewMediaProtocol(heos); err == nil {
        protocols.Register(proto)
        fmt.Println("Media control protocol registered")
    } else {
        fmt.Printf("Note: %v\n", err)
    }
}

// Always works: HTTP API, MQTT, TUI
```

**Pros:**
- ✅ Builds on all platforms (no cgo required for stub)
- ✅ TUI fully functional everywhere
- ✅ HTTP API/MQTT work everywhere
- ✅ Graceful degradation
- ✅ Simpler than Option 2

**Cons:**
- No desktop integration on macOS/Windows initially
- Users might expect native features

---

### Option 4: External Helper Process

```
Linux:   heostui → heosd-mpris   (D-Bus)
macOS:   heostui → heosd-nowplay (MediaPlayer.framework)
Windows: heostui → heosd-smtc    (System Media Transport)
```

**Communication:** HTTP API or Unix socket

**Pros:**
- Main binary pure Go, cross-platform
- Desktop integration optional add-on
- No cgo in main binary

**Cons:**
- Multiple binaries to maintain
- Complex packaging
- IPC overhead

---

## Recommended Approach

### **Phase 1: Protocol Abstraction + Stub** ⭐ (Immediate)

**Goal:** Make HeosTUI buildable and functional on all platforms

**Implementation:**
1. Move D-Bus code to `mpris_linux.go` with `//go:build linux`
2. Create `mpris_stub.go` with `//go:build !linux`
3. Update main.go to handle protocol creation failures gracefully
4. Ensure TUI, HTTP API, MQTT work without MPRIS

**Result:**
```bash
# Linux - Full functionality
go build .   # ✅ MPRIS + TUI + HTTP + MQTT

# macOS - TUI and network protocols
go build .   # ✅ TUI + HTTP + MQTT (no MPRIS, graceful message)

# Windows - TUI and network protocols
go build .   # ✅ TUI + HTTP + MQTT (no MPRIS, graceful message)
```

**Benefits:**
- Immediate cross-platform support
- No cgo required
- Clean, simple implementation
- Foundation for native integration later

---

### **Phase 2: Native macOS Support** (Future)

**Option A: AppleScript Integration (No cgo)**
```go
// nowplaying_darwin.go
//go:build darwin

func updateNowPlaying(media *NowPlayingMedia) error {
    script := fmt.Sprintf(`
        tell application "Music"
            set song_name to "%s"
            set artist_name to "%s"
        end tell
    `, media.Song, media.Artist)

    cmd := exec.Command("osascript", "-e", script)
    return cmd.Run()
}
```

**Pros:** No cgo, simple
**Cons:** Limited control, requires Music.app

**Option B: MediaPlayer Framework (cgo required)**
```go
// nowplaying_darwin.go
//go:build darwin

/*
#cgo LDFLAGS: -framework MediaPlayer
#import <MediaPlayer/MediaPlayer.h>

void updateNowPlaying(const char *title, const char *artist) {
    MPNowPlayingInfoCenter *center = [MPNowPlayingInfoCenter defaultCenter];
    // Set now playing info
}
*/
import "C"
```

**Pros:** Full native integration, media keys
**Cons:** cgo dependency, complex build

---

### **Phase 3: Native Windows Support** (Future)

**Windows Media Control API:**
```go
// mediacontrol_windows.go
//go:build windows

import "golang.org/x/sys/windows"

type WindowsMediaControl struct {
    // Windows.Media.Control integration
}
```

Requires:
- cgo or syscall/COM
- Windows 10+ API
- More research needed

---

## Build Tag Strategy

### File Naming Convention
```
# Linux-specific
mpris_linux.go              //go:build linux
notifications_linux.go      //go:build linux

# macOS-specific
nowplaying_darwin.go        //go:build darwin
applescript_darwin.go       //go:build darwin

# Windows-specific
mediacontrol_windows.go     //go:build windows

# Stub for unsupported platforms
mediacontrol_stub.go        //go:build !linux && !darwin && !windows
```

### Protocol Factory Pattern
```go
// protocols_factory.go
package main

// NewPlatformMediaProtocol creates the appropriate media protocol for the current OS
func NewPlatformMediaProtocol(heos *HeosClient) (Protocol, error) {
    // Implementation in platform-specific files
}
```

```go
// protocols_factory_linux.go
//go:build linux

func NewPlatformMediaProtocol(heos *HeosClient) (Protocol, error) {
    return NewMPRISServer(heos)
}
```

```go
// protocols_factory_darwin.go
//go:build darwin

func NewPlatformMediaProtocol(heos *HeosClient) (Protocol, error) {
    return NewNowPlayingProtocol(heos)
}
```

```go
// protocols_factory_stub.go
//go:build !linux && !darwin && !windows

func NewPlatformMediaProtocol(heos *HeosClient) (Protocol, error) {
    return nil, fmt.Errorf("media control not supported on this platform")
}
```

---

## Dependencies Impact

### Current Dependencies
```go
require (
    github.com/charmbracelet/bubbletea v1.3.10  // ✅ Cross-platform
    github.com/charmbracelet/lipgloss v1.1.0    // ✅ Cross-platform
    github.com/godbus/dbus/v5 v5.2.2            // ❌ Linux-only
)
```

### With Build Tags
```go
require (
    github.com/charmbracelet/bubbletea v1.3.10  // ✅ All platforms
    github.com/charmbracelet/lipgloss v1.1.0    // ✅ All platforms
)

// Platform-specific (only imported when building for that platform)
require github.com/godbus/dbus/v5 v5.2.2        // Linux only

// Future:
// require github.com/eclipse/paho.mqtt.golang v1.4.3  // All platforms (MQTT)
```

**Key Point:** With build tags, D-Bus is only imported on Linux builds, allowing macOS/Windows builds to succeed.

---

## Testing Strategy

### Cross-Platform CI
```yaml
# .github/workflows/multi-platform.yml
name: Multi-Platform Build

on: [push, pull_request]

jobs:
  build:
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
        go: ['1.22']
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go }}

      - name: Build
        run: go build -v ./...

      - name: Test
        run: go test -v ./...

      - name: Check TUI on ${{ matrix.os }}
        run: ./heostui --help
```

---

## User Experience by Platform

### Linux
```bash
$ heostui -ip 192.168.1.100
Connecting to HEOS at 192.168.1.100:1255
Using player: Denon AVR-S960H (ID: 1227816145)
MPRIS D-Bus interface registered           # ✅ Desktop integration
HTTP API started on :8080                   # ✅ Network control
MQTT bridge connected to localhost:1883     # ✅ Home automation
```

### macOS
```bash
$ heostui -ip 192.168.1.100
Connecting to HEOS at 192.168.1.100:1255
Using player: Denon AVR-S960H (ID: 1227816145)
Note: MPRIS not available on macOS          # ℹ️ Graceful message
HTTP API started on :8080                   # ✅ Network control
MQTT bridge connected to localhost:1883     # ✅ Home automation
# TUI works perfectly                       # ✅ Full keyboard control
```

### Windows
```bash
$ heostui.exe -ip 192.168.1.100
Connecting to HEOS at 192.168.1.100:1255
Using player: Denon AVR-S960H (ID: 1227816145)
Note: MPRIS not available on Windows        # ℹ️ Graceful message
HTTP API started on :8080                   # ✅ Network control
MQTT bridge connected to localhost:1883     # ✅ Home automation
# TUI works perfectly                       # ✅ Full keyboard control
```

**All users get:**
- ✅ Full TUI functionality
- ✅ HTTP API for web/mobile control
- ✅ MQTT for home automation
- ✅ All HEOS control features

**Linux users additionally get:**
- ✅ MPRIS desktop integration
- ✅ Media key support
- ✅ Panel controls

---

## Implementation Plan

### Step 1: Refactor D-Bus Code (Immediate)

**Goal:** Make D-Bus optional without breaking Linux functionality

1. **Rename `mpris.go` → `mpris_linux.go`**
   ```bash
   git mv mpris.go mpris_linux.go
   ```

2. **Add build tag:**
   ```go
   //go:build linux

   package main
   ```

3. **Create `mpris_stub.go`:**
   ```go
   //go:build !linux

   package main

   import "fmt"

   type MPRISServer struct{}

   func NewMPRISServer(heos *HeosClient) (*MPRISServer, error) {
       return nil, fmt.Errorf("MPRIS is only available on Linux")
   }

   // Stub implementations of Protocol interface methods
   func (m *MPRISServer) Name() string { return "MPRIS" }
   func (m *MPRISServer) Start() error { return nil }
   func (m *MPRISServer) Shutdown() error { return nil }
   func (m *MPRISServer) UpdateState(media *NowPlayingMedia, state string) error {
       return nil
   }
   ```

4. **Update `go.mod`:**
   ```go
   //go:build linux

   require github.com/godbus/dbus/v5 v5.2.2
   ```

5. **Test builds:**
   ```bash
   GOOS=linux go build .     # ✅ Should work
   GOOS=darwin go build .    # ✅ Should work (stub)
   GOOS=windows go build .   # ✅ Should work (stub)
   ```

### Step 2: Update Documentation

Update README.md with platform support matrix and installation instructions for each OS.

### Step 3: GitHub Actions

Add multi-platform build testing in CI workflow.

---

## Conclusion

**Recommended Path:**

1. **Now (Phase 1):** Use build tags with stub implementations
   - Builds on all platforms immediately
   - TUI + HTTP + MQTT work everywhere
   - MPRIS on Linux only (graceful degradation)
   - No cgo required

2. **Later (Phase 2):** Add native macOS support if demand exists
   - Start with AppleScript (simple, no cgo)
   - Consider MediaPlayer framework if needed

3. **Future (Phase 3):** Add native Windows support if demand exists
   - Research Windows Media Control API
   - Implement using syscall or COM

**Benefits of This Approach:**
- ✅ Immediate cross-platform support
- ✅ No complex cgo builds initially
- ✅ Clean, maintainable code
- ✅ Foundation for native integrations
- ✅ All core functionality works everywhere
- ✅ Desktop integration where available

**Trade-offs:**
- macOS/Windows users miss desktop integration initially
- Can add later based on user demand
- HTTP API + MQTT provide alternative control methods

This approach maximizes reach while minimizing complexity, allowing Linux users to keep their native MPRIS integration while enabling macOS/Windows users to use all core features.
