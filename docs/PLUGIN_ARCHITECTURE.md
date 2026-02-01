# Plugin Architecture Analysis for HeosTUI

Analysis of structural changes needed to make HeosTUI pluggable for integration with other terminal music players like tera, stmp, and others.

## Research: Target Projects

### 1. [Tera](https://github.com/shinokada/tera) (shinokada/tera)
**Architecture:**
- Language: Go 1.21+
- UI: Custom terminal UI (not a standard TUI framework)
- Backend: Radio Browser API (35,000+ radio stations)
- Audio: External `mpv` process
- Config: JSON for favorites, YAML for themes
- Plugin system: None

**Key Patterns:**
- Backend API abstraction (Radio Browser)
- External audio player (mpv subprocess)
- Simple configuration files
- Focused on internet radio streaming

---

### 2. [STMP](https://github.com/wildeyedskies/stmp) (wildeyedskies/stmp)
**Architecture:**
- Language: Go
- UI Framework: [tview](https://github.com/rivo/tview) (not Bubble Tea)
- Backend: Subsonic-compatible servers
- Audio: libmpv via [go-mpv](https://github.com/gen2brain/go-mpv) bindings
- Protocol: MPRIS2 support (mpris2.go)
- Plugin system: None

**Key Patterns:**
- Backend API client (Subsonic)
- Embedded audio library (libmpv)
- Multiple TUI views (folders, queue, playlists, logs)
- MPRIS integration (like HeosTUI!)

---

### 3. listnr (sammywyy/listnr)
**Status:** Could not find this repository. May not exist or may have been removed.

---

## Current HeosTUI Architecture

### Component Overview

```
┌──────────────────────────────────────────────┐
│              main.go (TUI)                   │
│         (Bubble Tea framework)               │
└──────────────┬───────────────────────────────┘
               │
               ├─> HeosClient (heos.go)
               │   └─> HEOS TCP Protocol (hardcoded)
               │
               ├─> ProtocolManager (protocols.go)
               │   ├─> MPRIS (mpris_linux.go)
               │   └─> Notifications (notifications_linux.go)
               │
               └─> Service (service.go)
                   ├─> Pandora (pandora.go)
                   └─> Generic
```

### Current Abstractions

**✅ Already abstracted:**
1. **Protocol interface** (protocols.go) - Clean abstraction for MPRIS, notifications, etc.
2. **Service interface** (service.go) - Abstraction for music service features (Pandora, etc.)

**❌ Not abstracted:**
1. **Backend** - HeosClient is concrete, not behind an interface
2. **TUI** - Bubble Tea is hardcoded in main.go
3. **Audio playback** - HEOS device handles audio (implicit, not abstracted)
4. **Configuration** - Command-line flags only, no plugin config system

---

## Problem Analysis

### Why Current Architecture Isn't Pluggable

**Issue #1: Concrete Backend**
```go
// main.go - HeosClient is concrete
heos := NewHeosClient(config.HeosIP, config.HeosPort, config.PlayerID)

// TUI directly uses HeosClient
func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    err = m.heos.Play()  // ❌ Tightly coupled to HEOS
    err = m.heos.Next()
    // ...
}
```

**Issue #2: No Backend Interface**
- No way to swap HEOS for Subsonic, MPD, Radio Browser, Spotify, etc.
- Every call to `m.heos.Play()` assumes HEOS protocol

**Issue #3: TUI Framework Coupling**
- Bubble Tea is great, but other players use tview, ncurses, custom UIs
- No way for tera or stmp to reuse HeosTUI's HEOS backend

**Issue #4: Audio Playback Not Abstracted**
- HEOS device handles audio playback
- No abstraction for local audio (mpv, libmpv, etc.)
- Can't support local file playback

---

## Plugin Architecture Design

### Goal: Make HeosTUI a Platform

**Vision:**
1. **Backend plugins** - Support HEOS, Subsonic, MPD, Radio Browser, Spotify, etc.
2. **Frontend plugins** - Allow different TUIs (Bubble Tea, tview, web UI, etc.)
3. **Audio plugins** - Support HEOS hardware, mpv, libmpv, ALSA, etc.
4. **Protocol plugins** - Already exists (MPRIS, HTTP, MQTT, etc.)

### Architecture Layers

```
┌─────────────────────────────────────────────────────────┐
│                   Frontend Layer                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐     │
│  │ Bubble Tea  │  │   tview     │  │   Web UI    │     │
│  │    TUI      │  │    TUI      │  │   (HTTP)    │     │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘     │
└─────────┼─────────────────┼─────────────────┼───────────┘
          │                 │                 │
          └─────────────────┴─────────────────┘
                            │
┌───────────────────────────┼────────────────────────────┐
│                    Core Engine                         │
│                 (Backend Interface)                    │
│                                                        │
│  type MusicBackend interface {                        │
│      Play() error                                     │
│      Pause() error                                    │
│      Next() error                                     │
│      GetNowPlaying() (*TrackInfo, error)             │
│      // ...                                           │
│  }                                                    │
└───────────────────────────┬────────────────────────────┘
                            │
          ┌─────────────────┴─────────────────┐
          │                                   │
┌─────────┴────────┐              ┌──────────┴────────┐
│  Backend Layer   │              │   Audio Layer     │
│                  │              │                   │
│  ┌────────────┐  │              │  ┌─────────────┐ │
│  │   HEOS     │  │              │  │ HEOS Device │ │
│  │  Backend   │  │              │  │   Audio     │ │
│  └────────────┘  │              │  └─────────────┘ │
│                  │              │                   │
│  ┌────────────┐  │              │  ┌─────────────┐ │
│  │  Subsonic  │  │              │  │     mpv     │ │
│  │  Backend   │  │              │  │   Process   │ │
│  └────────────┘  │              │  └─────────────┘ │
│                  │              │                   │
│  ┌────────────┐  │              │  ┌─────────────┐ │
│  │Radio Browser│ │              │  │   libmpv    │ │
│  │  Backend   │  │              │  │   Library   │ │
│  └────────────┘  │              │  └─────────────┘ │
└──────────────────┘              └───────────────────┘
```

---

## Structural Changes Needed

### Phase 1: Backend Abstraction (Essential)

**1. Create backend interface**

Create `backend/interface.go`:
```go
package backend

import "time"

// MusicBackend represents any music playback backend (HEOS, Subsonic, MPD, etc.)
type MusicBackend interface {
    // Connection
    Connect() error
    Close() error
    IsConnected() bool

    // Playback control
    Play() error
    Pause() error
    Stop() error
    Next() error
    Previous() error

    // Volume control
    VolumeUp() error
    VolumeDown() error
    SetVolume(level int) error
    GetVolume() (int, error)

    // State queries
    GetPlayState() (PlayState, error)
    GetNowPlaying() (*TrackInfo, error)

    // Backend info
    Name() string
    Capabilities() BackendCapabilities
}

// TrackInfo represents universal track metadata
type TrackInfo struct {
    Title    string
    Artist   string
    Album    string
    Station  string  // For radio/streaming
    Duration time.Duration
    Position time.Duration
    ImageURL string
    Type     string  // "song", "station", "podcast", etc.
}

// PlayState represents playback state
type PlayState string

const (
    StatePlaying PlayState = "playing"
    StatePaused  PlayState = "paused"
    StateStopped PlayState = "stopped"
    StateUnknown PlayState = "unknown"
)

// BackendCapabilities describes what a backend supports
type BackendCapabilities struct {
    SupportsPrevious bool
    SupportsSeek     bool
    SupportsVolume   bool
    SupportsQueue    bool
    SupportsSearch   bool
    SupportsLibrary  bool
}
```

**2. Convert HeosClient to implement backend interface**

Create `backend/heos/heos.go`:
```go
package heos

import (
    "heostui/backend"
    // ...
)

// Backend implements backend.MusicBackend for HEOS
type Backend struct {
    host     string
    port     string
    playerID string
    conn     net.Conn
}

// NewBackend creates a new HEOS backend
func NewBackend(host, port, playerID string) *Backend {
    return &Backend{
        host:     host,
        port:     port,
        playerID: playerID,
    }
}

// Name returns the backend name
func (h *Backend) Name() string {
    return "HEOS"
}

// Capabilities returns HEOS capabilities
func (h *Backend) Capabilities() backend.BackendCapabilities {
    return backend.BackendCapabilities{
        SupportsPrevious: true,
        SupportsSeek:     false,  // HEOS doesn't provide seek
        SupportsVolume:   true,
        SupportsQueue:    false,  // Limited by HEOS
        SupportsSearch:   false,  // Service-specific
        SupportsLibrary:  false,  // Service-controlled
    }
}

// Play starts playback (implements backend.MusicBackend)
func (h *Backend) Play() error {
    cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=play", h.playerID)
    _, err := h.sendCommand(cmd)
    return err
}

// GetNowPlaying returns current track info (implements backend.MusicBackend)
func (h *Backend) GetNowPlaying() (*backend.TrackInfo, error) {
    cmd := fmt.Sprintf("heos://player/get_now_playing_media?pid=%s", h.playerID)
    resp, err := h.sendCommand(cmd)
    if err != nil {
        return nil, err
    }

    // Parse HEOS response and convert to universal TrackInfo
    media := parseHeosMedia(resp.Payload)

    return &backend.TrackInfo{
        Title:    media.Song,
        Artist:   media.Artist,
        Album:    media.Album,
        Station:  media.Station,
        ImageURL: media.ImageURL,
        Type:     media.Type,
    }, nil
}

// ... implement all other methods
```

**3. Update main.go to use backend interface**

```go
// main.go
import (
    "heostui/backend"
    "heostui/backend/heos"
    // Future: "heostui/backend/subsonic"
    // Future: "heostui/backend/mpd"
)

type model struct {
    backend     backend.MusicBackend  // ✅ Interface, not concrete
    protocols   *ProtocolManager
    service     Service
    // ...
}

func main() {
    // Create backend based on config
    var musicBackend backend.MusicBackend

    switch config.BackendType {
    case "heos":
        musicBackend = heos.NewBackend(config.HeosIP, config.HeosPort, config.PlayerID)
    case "subsonic":
        musicBackend = subsonic.NewBackend(config.SubsonicURL, config.SubsonicUser, config.SubsonicPassword)
    case "mpd":
        musicBackend = mpd.NewBackend(config.MPDHost, config.MPDPort)
    default:
        fmt.Println("Unknown backend type")
        os.Exit(1)
    }

    // Rest of main() uses musicBackend interface
    p := tea.NewProgram(initialModel(musicBackend, protocols))
    p.Run()
}
```

---

### Phase 2: Frontend Abstraction (For Plugin Support)

**1. Create frontend interface**

Create `frontend/interface.go`:
```go
package frontend

import (
    "heostui/backend"
)

// Frontend represents any UI implementation
type Frontend interface {
    // Run starts the frontend (blocking)
    Run() error

    // Shutdown stops the frontend
    Shutdown() error

    // SetBackend connects the frontend to a music backend
    SetBackend(backend backend.MusicBackend)

    // Name returns the frontend name
    Name() string
}

// FrontendFactory creates frontend instances
type FrontendFactory func(config map[string]interface{}) (Frontend, error)

// Registry of available frontends
var frontendRegistry = make(map[string]FrontendFactory)

// Register registers a new frontend type
func Register(name string, factory FrontendFactory) {
    frontendRegistry[name] = factory
}

// Create creates a frontend by name
func Create(name string, config map[string]interface{}) (Frontend, error) {
    factory, exists := frontendRegistry[name]
    if !exists {
        return nil, fmt.Errorf("unknown frontend: %s", name)
    }
    return factory(config)
}
```

**2. Convert Bubble Tea TUI to implement frontend interface**

Create `frontend/bubbletea/bubbletea.go`:
```go
package bubbletea

import (
    "heostui/backend"
    "heostui/frontend"
    tea "github.com/charmbracelet/bubbletea"
)

// BubbleTeaFrontend implements frontend.Frontend
type BubbleTeaFrontend struct {
    backend   backend.MusicBackend
    program   *tea.Program
    protocols *ProtocolManager
}

func init() {
    // Register this frontend
    frontend.Register("bubbletea", NewBubbleTeaFrontend)
}

// NewBubbleTeaFrontend creates a Bubble Tea frontend
func NewBubbleTeaFrontend(config map[string]interface{}) (frontend.Frontend, error) {
    return &BubbleTeaFrontend{}, nil
}

// Name returns the frontend name
func (f *BubbleTeaFrontend) Name() string {
    return "Bubble Tea TUI"
}

// SetBackend connects to a music backend
func (f *BubbleTeaFrontend) SetBackend(backend backend.MusicBackend) {
    f.backend = backend
}

// Run starts the TUI (implements frontend.Frontend)
func (f *BubbleTeaFrontend) Run() error {
    m := initialModel(f.backend, f.protocols)
    f.program = tea.NewProgram(m)
    _, err := f.program.Run()
    return err
}

// Shutdown stops the TUI
func (f *BubbleTeaFrontend) Shutdown() error {
    if f.program != nil {
        f.program.Quit()
    }
    return nil
}

// Internal model using backend interface
type model struct {
    backend   backend.MusicBackend  // ✅ Interface
    protocols *ProtocolManager
    // ...
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
    switch msg.String() {
    case " ", "p":
        err = m.backend.Play()  // ✅ Works with any backend
    case "n":
        err = m.backend.Next()  // ✅ Works with any backend
    // ...
    }
}
```

**3. Main becomes frontend launcher**

```go
// main.go
func main() {
    config := parseFlags()

    // Create backend
    musicBackend := createBackend(config)

    // Create frontend
    ui, err := frontend.Create(config.FrontendType, config.FrontendConfig)
    if err != nil {
        fmt.Printf("Failed to create frontend: %v\n", err)
        os.Exit(1)
    }

    // Connect backend to frontend
    ui.SetBackend(musicBackend)

    // Create and register protocols
    protocols := NewProtocolManager()
    defer protocols.ShutdownAll()

    if config.EnableMPRIS {
        mpris, _ := NewMPRISServer(musicBackend)  // ✅ MPRIS works with any backend
        protocols.Register(mpris)
    }

    // Run frontend
    if err := ui.Run(); err != nil {
        fmt.Printf("Error: %v\n", err)
        os.Exit(1)
    }
}
```

---

### Phase 3: Plugin System (Advanced)

**1. Plugin discovery and loading**

Create `plugins/loader.go`:
```go
package plugins

import (
    "plugin"
    "heostui/backend"
    "heostui/frontend"
)

// Plugin represents a loadable plugin (.so file)
type Plugin struct {
    Name    string
    Version string
    Type    string  // "backend", "frontend", "protocol"
}

// LoadPlugin loads a plugin from a .so file
func LoadPlugin(path string) (*Plugin, error) {
    p, err := plugin.Open(path)
    if err != nil {
        return nil, err
    }

    // Look for plugin metadata
    metaSym, err := p.Lookup("PluginMeta")
    if err != nil {
        return nil, err
    }

    meta := metaSym.(*Plugin)

    // Register based on type
    switch meta.Type {
    case "backend":
        registerBackendPlugin(p)
    case "frontend":
        registerFrontendPlugin(p)
    case "protocol":
        registerProtocolPlugin(p)
    }

    return meta, nil
}

// LoadPluginsFromDir loads all plugins from a directory
func LoadPluginsFromDir(dir string) error {
    // Scan ~/.config/heostui/plugins/
    // Load all *.so files
    // Register them
}
```

**2. Plugin configuration**

Create `~/.config/heostui/config.yaml`:
```yaml
# HeosTUI Configuration

# Backend configuration
backend:
  type: heos  # heos, subsonic, mpd, radiobrowser, spotify
  heos:
    ip: 10.0.0.82
    port: 1255
    player_id: "1227816145"
  subsonic:
    url: https://music.example.com
    username: user
    password: pass
  mpd:
    host: localhost
    port: 6600

# Frontend configuration
frontend:
  type: bubbletea  # bubbletea, tview, web, minimal
  theme: ncmpcpp
  layout: standard

# Protocols
protocols:
  mpris:
    enabled: true
  notifications:
    enabled: true
  http_api:
    enabled: false
    port: 8080
  mqtt:
    enabled: false
    broker: tcp://localhost:1883

# Plugins
plugins:
  dir: ~/.config/heostui/plugins
  enabled:
    - spotify-backend
    - web-frontend
```

---

## Example: Creating a Subsonic Backend Plugin

**Directory structure:**
```
heostui/
  backend/
    interface.go       # ✅ Backend interface
    heos/
      heos.go          # ✅ HEOS backend
    subsonic/          # ✅ NEW
      subsonic.go      # Subsonic backend
```

**Implementation:**
```go
// backend/subsonic/subsonic.go
package subsonic

import (
    "heostui/backend"
    "github.com/deluan/subsonic-go"  // Subsonic API client
)

type Backend struct {
    client   *subsonic.Client
    url      string
    username string
    password string
}

func NewBackend(url, username, password string) *Backend {
    return &Backend{
        url:      url,
        username: username,
        password: password,
    }
}

func (s *Backend) Name() string {
    return "Subsonic"
}

func (s *Backend) Capabilities() backend.BackendCapabilities {
    return backend.BackendCapabilities{
        SupportsPrevious: true,
        SupportsSeek:     true,   // ✅ Subsonic supports seek
        SupportsVolume:   false,  // ❌ Subsonic is server-side
        SupportsQueue:    true,   // ✅ Subsonic has queue
        SupportsSearch:   true,   // ✅ Subsonic has search
        SupportsLibrary:  true,   // ✅ Subsonic has library
    }
}

func (s *Backend) Connect() error {
    s.client = subsonic.NewClient(s.url, s.username, s.password)
    _, err := s.client.Ping()
    return err
}

func (s *Backend) Play() error {
    // Send play command to Subsonic server
    return s.client.Play()
}

func (s *Backend) GetNowPlaying() (*backend.TrackInfo, error) {
    nowPlaying, err := s.client.GetNowPlaying()
    if err != nil {
        return nil, err
    }

    return &backend.TrackInfo{
        Title:    nowPlaying.Title,
        Artist:   nowPlaying.Artist,
        Album:    nowPlaying.Album,
        Duration: nowPlaying.Duration,
        Position: nowPlaying.Position,
        ImageURL: s.client.GetCoverArtURL(nowPlaying.CoverArt),
    }, nil
}

// ... implement all backend.MusicBackend methods
```

Now you can use HeosTUI with Subsonic:
```bash
heostui --backend subsonic --subsonic-url https://music.example.com
```

---

## Example: Creating a tview Frontend Plugin

**For integration with STMP's tview UI:**

```go
// frontend/tview/tview.go
package tview

import (
    "heostui/backend"
    "heostui/frontend"
    "github.com/rivo/tview"
)

type TviewFrontend struct {
    backend backend.MusicBackend
    app     *tview.Application
    // ... tview components
}

func init() {
    frontend.Register("tview", NewTviewFrontend)
}

func (t *TviewFrontend) Run() error {
    t.app = tview.NewApplication()

    // Create tview pages (like STMP)
    pages := tview.NewPages()
    pages.AddPage("queue", t.createQueueView(), true, true)
    pages.AddPage("folders", t.createFoldersView(), true, false)
    pages.AddPage("playlists", t.createPlaylistsView(), true, false)

    // Run tview app
    return t.app.SetRoot(pages, true).Run()
}

func (t *TviewFrontend) createQueueView() *tview.List {
    list := tview.NewList()

    // Poll backend for queue
    go func() {
        for {
            nowPlaying, _ := t.backend.GetNowPlaying()
            if nowPlaying != nil {
                list.AddItem(nowPlaying.Title, nowPlaying.Artist, 0, nil)
            }
            time.Sleep(5 * time.Second)
        }
    }()

    return list
}
```

Now STMP users can use HeosTUI's HEOS backend:
```bash
heostui --backend heos --frontend tview --ip 10.0.0.82
```

---

## Benefits of Plugin Architecture

### For HeosTUI Users:
1. **Backend choice** - Use HEOS, Subsonic, MPD, Spotify, etc.
2. **UI choice** - Use Bubble Tea, tview, web UI, minimal CLI
3. **Extensibility** - Add new backends without modifying core
4. **Flexibility** - Mix and match components

### For tera Users:
```bash
# Use HeosTUI's HEOS backend with tera's UI
heostui --backend heos --frontend tera-compatible --ip 10.0.0.82
```

### For stmp Users:
```bash
# Use HeosTUI's HEOS backend with stmp's tview UI
heostui --backend heos --frontend tview --ip 10.0.0.82
```

### For Plugin Developers:
1. **Clear interfaces** - Easy to implement
2. **Hot-loading** - Load plugins without recompiling
3. **Distribution** - Share plugins as .so files
4. **Ecosystem** - Build on existing base

---

## Implementation Roadmap

### Phase 1: Backend Abstraction (Essential)
**Time:** 1-2 weeks

1. Create `backend/interface.go` with MusicBackend interface
2. Move current HEOS code to `backend/heos/`
3. Update main.go to use backend interface
4. Update protocols to use backend interface
5. Test with existing HEOS functionality

**Result:** HEOS backend behind interface, no functionality loss

---

### Phase 2: Additional Backends (Medium Priority)
**Time:** 1 week per backend

1. Implement Subsonic backend (`backend/subsonic/`)
2. Implement MPD backend (`backend/mpd/`)
3. Implement Radio Browser backend (`backend/radiobrowser/`)
4. Add backend selection to config.yaml

**Result:** Users can choose backend, multiple backend support

---

### Phase 3: Frontend Abstraction (Advanced)
**Time:** 2-3 weeks

1. Create `frontend/interface.go`
2. Move Bubble Tea TUI to `frontend/bubbletea/`
3. Implement tview frontend (`frontend/tview/`)
4. Implement web UI frontend (`frontend/web/`)
5. Add frontend selection to config

**Result:** Multiple UI options, tera/stmp compatibility

---

### Phase 4: Plugin System (Optional)
**Time:** 2-3 weeks

1. Implement plugin loader (`plugins/loader.go`)
2. Support .so plugin loading
3. Create plugin SDK with examples
4. Document plugin API
5. Create plugin registry/marketplace

**Result:** Community can extend HeosTUI

---

## Directory Structure After Refactoring

```
heostui/
  backend/
    interface.go          # MusicBackend interface
    heos/
      heos.go             # HEOS implementation
    subsonic/
      subsonic.go         # Subsonic implementation
    mpd/
      mpd.go              # MPD implementation
    radiobrowser/
      radiobrowser.go     # Radio Browser implementation

  frontend/
    interface.go          # Frontend interface
    bubbletea/
      bubbletea.go        # Bubble Tea TUI
    tview/
      tview.go            # tview TUI (STMP-compatible)
    web/
      web.go              # Web UI (HTTP server)

  protocols/              # Rename from root
    interface.go          # Protocol interface (already exists)
    mpris/
      mpris_linux.go
      mpris_stub.go
    notifications/
      notifications_linux.go
      notifications_stub.go
    http/
      http.go             # HTTP API
    mqtt/
      mqtt.go             # MQTT bridge

  plugins/
    loader.go             # Plugin discovery and loading
    sdk.go                # Plugin development SDK

  config/
    config.go             # Configuration management
    config.yaml.example   # Example config file

  cmd/
    heostui/
      main.go             # Main entry point

  docs/
    PLUGIN_ARCHITECTURE.md  # This document
    PLUGIN_DEVELOPMENT.md   # Plugin developer guide
    BACKENDS.md             # Available backends
    FRONTENDS.md            # Available frontends
```

---

## Migration Path

### For Existing Users (No Breaking Changes):

**Before:**
```bash
heostui -ip 10.0.0.82
```

**After (default behavior same):**
```bash
heostui -ip 10.0.0.82  # Still works, uses HEOS backend + Bubble Tea frontend
```

**New capabilities:**
```bash
# Use Subsonic instead of HEOS
heostui --backend subsonic --subsonic-url https://music.example.com

# Use tview UI instead of Bubble Tea
heostui -ip 10.0.0.82 --frontend tview

# Use config file
heostui --config ~/.config/heostui/config.yaml
```

---

## Comparison: Before and After

### Before (Monolithic):
```go
// main.go
heos := NewHeosClient("10.0.0.82", "1255", "123")
err := heos.Play()  // ❌ Tightly coupled to HEOS
```

### After (Pluggable):
```go
// main.go
backend := backend.Create(config.BackendType, config.BackendConfig)
err := backend.Play()  // ✅ Works with any backend
```

### Plugin Example (Spotify):
```go
// plugins/spotify/spotify.go
package main

import "heostui/backend"

type SpotifyBackend struct {
    client *spotify.Client
}

func (s *SpotifyBackend) Play() error {
    return s.client.Play(context.Background())
}

// Export plugin metadata
var PluginMeta = &plugins.Plugin{
    Name:    "Spotify Backend",
    Version: "1.0.0",
    Type:    "backend",
}

// Export factory function
func NewBackend(config map[string]interface{}) (backend.MusicBackend, error) {
    return &SpotifyBackend{}, nil
}
```

Build as plugin:
```bash
go build -buildmode=plugin -o spotify.so plugins/spotify/spotify.go
mv spotify.so ~/.config/heostui/plugins/
```

Use:
```bash
heostui --backend spotify --spotify-client-id XXX
```

---

## Recommendations

### Essential (Phase 1):
✅ **Implement backend abstraction immediately**
- Most valuable change
- Enables multiple backends
- No user-facing changes (backward compatible)
- Relatively simple refactoring

### High Value (Phase 2):
✅ **Add Subsonic backend**
- Large user base (STMP, navidrome, airsonic)
- Well-documented API
- Complements HEOS (local library vs streaming)

✅ **Add Radio Browser backend**
- Integrates with tera
- 35,000+ radio stations
- Simple REST API

### Medium Value (Phase 3):
⚠️ **Frontend abstraction**
- More complex
- Benefits plugin ecosystem more than users
- Consider deferring until Phase 2 complete

### Optional (Phase 4):
⚠️ **Plugin system (.so loading)**
- Cool but complex
- Security concerns
- Versioning challenges
- Most users won't create plugins

**Alternative:** Just provide backend/frontend interfaces in Go, let users import as libraries

---

## Integration Examples

### Example 1: Using HeosTUI Backend in tera

**tera currently:**
```bash
# tera - Internet radio player
tera
# Uses: mpv + Radio Browser API
```

**With HeosTUI backend:**
```bash
# tera with HEOS backend for internet radio
heostui --backend heos --frontend tera-ui --ip 10.0.0.82
# Or:
tera --backend heostui --heos-ip 10.0.0.82
```

### Example 2: Using HeosTUI Backend in STMP

**STMP currently:**
```bash
# STMP - Subsonic client
stmp
# Uses: libmpv + Subsonic API + tview
```

**With HeosTUI backend:**
```bash
# STMP with HEOS backend
heostui --backend heos --frontend stmp-ui --ip 10.0.0.82
# Or:
stmp --backend heostui --heos-ip 10.0.0.82
```

### Example 3: Unified Music Player

**Single binary, multiple backends:**
```bash
# Play HEOS devices
musicplayer --backend heos --ip 10.0.0.82

# Play Subsonic library
musicplayer --backend subsonic --url https://music.example.com

# Play internet radio
musicplayer --backend radiobrowser

# Play MPD server
musicplayer --backend mpd --host localhost
```

---

## Conclusion

### Current State:
- ❌ Monolithic (TUI + HEOS tightly coupled)
- ❌ Cannot swap backends
- ❌ Cannot swap frontends
- ✅ Protocol abstraction exists (MPRIS, Notifications)

### After Phase 1 (Backend Abstraction):
- ✅ Multiple backends (HEOS, Subsonic, MPD, etc.)
- ✅ Backend interface
- ❌ TUI still Bubble Tea only
- ✅ Backward compatible

### After Phase 2 (Additional Backends):
- ✅ HEOS, Subsonic, MPD, Radio Browser backends
- ✅ Users can choose backend
- ✅ Config file support
- ✅ Community can add backends

### After Phase 3 (Frontend Abstraction):
- ✅ Multiple frontends (Bubble Tea, tview, web)
- ✅ Frontend interface
- ✅ tera/stmp compatibility
- ✅ Full plugin ecosystem

### Recommendation:
**Start with Phase 1 (backend abstraction)**
- High value, low risk
- Enables backend diversity
- Backward compatible
- Foundation for future phases

---

## Sources

- [Tera GitHub Repository](https://github.com/shinokada/tera)
- [STMP GitHub Repository](https://github.com/wildeyedskies/stmp)
- [Bubble Tea Framework](https://github.com/charmbracelet/bubbletea)
- [tview Framework](https://github.com/rivo/tview)
