# Control Protocol Analysis

Evaluation of control protocols HeosTUI should consider implementing beyond the current MPRIS D-Bus interface.

## Current Implementation

**MPRIS (Media Player Remote Interfacing Specification)** ✅ Implemented
- **Protocol:** D-Bus (org.mpris.MediaPlayer2.heostui)
- **Scope:** Local desktop integration
- **Benefits:** Media keys, panel controls, desktop environment integration
- **Status:** Fully implemented in mpris.go

---

## Recommended Protocols

### Priority 1: Desktop Integration

#### 1. D-Bus Notifications (org.freedesktop.Notifications)

**Purpose:** Display "Now Playing" notifications on desktop

**Benefits:**
- ✅ Show track changes with album art
- ✅ Non-intrusive playback feedback
- ✅ Works with all Linux desktop environments
- ✅ Complements existing MPRIS integration
- ✅ Already have D-Bus connection

**Implementation Complexity:** Low ⭐
- Use existing godbus/dbus library
- ~50-100 lines of code
- Send notification on track change

**Use Case:**
```go
// When track changes, show notification:
// "Now Playing"
// "Song Title - Artist Name"
// Album art (if available)
```

**Example:**
```bash
# Notification appears when track changes:
┌─────────────────────────────────┐
│ ♪ Now Playing                   │
│ Song Title                      │
│ Artist - Album                  │
└─────────────────────────────────┘
```

**Recommendation:** ⭐⭐⭐⭐⭐ Highly recommended
- Low complexity, high user value
- Natural extension of current D-Bus work
- Improves desktop experience significantly

---

### Priority 2: Network/Remote Control

#### 2. REST/HTTP API

**Purpose:** Web-based control and mobile app support

**Benefits:**
- ✅ Control from any device on network
- ✅ Foundation for web interface
- ✅ Mobile app integration
- ✅ Scriptable with curl/wget
- ✅ Language-agnostic clients

**Implementation Complexity:** Medium ⭐⭐
- Add HTTP server (net/http)
- JSON API endpoints
- ~200-300 lines of code
- Optional: WebSocket for real-time updates

**API Design:**
```
GET  /api/status          # Get current playback state
GET  /api/nowplaying      # Get current track info
POST /api/play            # Play
POST /api/pause           # Pause
POST /api/next            # Next track
POST /api/volume/up       # Volume up
POST /api/volume/down     # Volume down
```

**Example Usage:**
```bash
# Control from any device
curl http://heostui.local:8080/api/play
curl http://heostui.local:8080/api/nowplaying

# Returns:
{
  "song": "Song Title",
  "artist": "Artist Name",
  "album": "Album Name",
  "state": "playing"
}
```

**Recommendation:** ⭐⭐⭐⭐ Recommended
- Enables web/mobile interfaces
- Good foundation for future expansion
- Useful for scripting and automation

---

#### 3. MPD Protocol (Music Player Daemon)

**Purpose:** Compatibility with 100+ existing MPD clients

**Benefits:**
- ✅ Instant access to mature MPD clients (ncmpcpp, Cantata, M.A.L.P.)
- ✅ Well-documented protocol
- ✅ Network support built-in
- ✅ Large existing ecosystem
- ✅ Mobile apps (MPDroid, M.A.L.P.)

**Implementation Complexity:** High ⭐⭐⭐⭐
- Complex text-based protocol
- Many commands to implement
- ~500-800 lines of code
- Need to map HEOS concepts to MPD model

**Protocol Overview:**
```
# MPD protocol is line-based:
Client: play
Server: OK

Client: status
Server: volume: 75
        state: play
        song: 5
        OK
```

**Challenges:**
- MPD expects playlist model (HEOS is service/station based)
- Command coverage is extensive
- Some features won't map (browse, playlists)
- Could implement subset (playback control only)

**Recommendation:** ⭐⭐⭐ Consider for later
- High value but significant complexity
- Better to implement REST API first
- Could implement minimal subset for playback control

---

### Priority 3: Home Automation

#### 4. MQTT (Message Queuing Telemetry Transport)

**Purpose:** Home automation and IoT integration

**Benefits:**
- ✅ Home Assistant integration
- ✅ OpenHAB, Node-RED support
- ✅ Lightweight pub/sub protocol
- ✅ Perfect for home automation scenarios
- ✅ Bi-directional updates

**Implementation Complexity:** Medium ⭐⭐
- MQTT client library (eclipse/paho.mqtt.golang)
- Topic design for commands/state
- ~150-250 lines of code

**Topic Design:**
```
# Command topics (subscribe):
heostui/command/play
heostui/command/pause
heostui/command/next
heostui/command/volume/set

# State topics (publish):
heostui/state/playing     # true/false
heostui/state/track       # JSON track info
heostui/state/volume      # 0-100

# Discovery (Home Assistant):
homeassistant/media_player/heostui/config
```

**Home Assistant Integration:**
```yaml
# Automatically discovered:
media_player:
  - platform: mqtt
    name: "HEOS via HeosTUI"
    state_topic: "heostui/state/playing"
    command_topic: "heostui/command/play"
```

**Recommendation:** ⭐⭐⭐⭐ Recommended
- Strong use case for home automation users
- Medium complexity, high value
- Home Assistant auto-discovery is powerful

---

#### 5. Home Assistant WebSocket API

**Purpose:** Direct Home Assistant integration

**Benefits:**
- ✅ Native Home Assistant entity
- ✅ Shows up in UI automatically
- ✅ Automation support
- ✅ No MQTT broker needed

**Implementation Complexity:** Medium-High ⭐⭐⭐
- WebSocket client for HA
- Entity state management
- ~200-300 lines of code
- Requires Home Assistant configuration

**Recommendation:** ⭐⭐ Optional
- MQTT is more flexible (works with multiple platforms)
- Prefer MQTT for home automation integration

---

### Priority 4: Mobile Device Integration

#### 6. KDE Connect Protocol

**Purpose:** Control from Android/iOS phone

**Benefits:**
- ✅ Media control from phone
- ✅ Notifications to phone
- ✅ Works with KDE Connect and GSConnect (GNOME)
- ✅ Cross-platform (Linux, Android, iOS, Windows)

**Implementation Complexity:** High ⭐⭐⭐⭐
- Complex protocol (TLS, pairing, plugins)
- Multiple packet types
- ~500+ lines of code
- Significant testing required

**Recommendation:** ⭐⭐ Low priority
- MPRIS already provides media control
- REST API better for custom mobile apps
- High complexity for limited additional value

---

### Priority 5: Advanced Protocols

#### 7. gRPC

**Purpose:** Efficient remote procedure calls

**Benefits:**
- ✅ Type-safe API
- ✅ Efficient binary protocol
- ✅ Code generation for clients
- ✅ Bi-directional streaming

**Implementation Complexity:** Medium ⭐⭐⭐
- Protocol buffer definitions
- gRPC server setup
- ~200-300 lines + .proto files
- Client library generation

**Recommendation:** ⭐⭐ Low priority
- Overkill for current scope
- REST API simpler and more accessible
- Consider only if performance becomes critical

---

## Comparison Matrix

| Protocol | Complexity | Value | Use Case | Recommendation |
|----------|-----------|-------|----------|----------------|
| **D-Bus Notifications** | ⭐ Low | ⭐⭐⭐⭐⭐ | Desktop notifications | **Implement first** |
| **REST/HTTP API** | ⭐⭐ Medium | ⭐⭐⭐⭐ | Web/mobile control | **Implement next** |
| **MQTT** | ⭐⭐ Medium | ⭐⭐⭐⭐ | Home automation | **Recommended** |
| **MPD Protocol** | ⭐⭐⭐⭐ High | ⭐⭐⭐ | MPD client compat | Consider later |
| **KDE Connect** | ⭐⭐⭐⭐ High | ⭐⭐ | Mobile control | Low priority |
| **gRPC** | ⭐⭐⭐ Medium | ⭐⭐ | Efficient RPC | Low priority |
| **HA WebSocket** | ⭐⭐⭐ Med-High | ⭐⭐ | Home Assistant | Use MQTT instead |

---

## Recommended Implementation Order

### Phase 1: Enhanced Desktop Experience (Next Release)
**Goal:** Improve desktop integration with minimal effort

1. **D-Bus Notifications** (~1-2 days)
   - Show track changes
   - Album art support
   - Configurable via flag

**Benefits:**
- Low effort, high impact
- Complements existing MPRIS work
- Better desktop experience

---

### Phase 2: Network Control (Medium Term)
**Goal:** Enable remote control and scripting

2. **REST/HTTP API** (~3-5 days)
   - JSON endpoints for control
   - WebSocket for real-time updates
   - CORS support for web clients
   - Optional flag: `--api-port 8080`

3. **MQTT Support** (~3-5 days)
   - Home automation integration
   - Home Assistant auto-discovery
   - Configurable broker
   - Optional flag: `--mqtt-broker tcp://localhost:1883`

**Benefits:**
- Foundation for web/mobile interfaces
- Home automation integration
- Scripting and automation support

---

### Phase 3: Advanced Integration (Long Term)
**Goal:** Maximum compatibility and ecosystem integration

4. **MPD Protocol Subset** (~1-2 weeks)
   - Implement core playback commands
   - Status/currentsong commands
   - Skip full playlist/browse support
   - Focus on remote control use case

**Benefits:**
- Compatibility with mature MPD clients
- Mobile apps (MPDroid, M.A.L.P.)
- Network control from any device

---

## Protocol-Specific Recommendations

### D-Bus Notifications: Implementation Guide

**Flag:**
```bash
heostui --notifications     # Enable desktop notifications
```

**Code Structure:**
```go
// notifications.go
type NotificationService struct {
    conn    *dbus.Conn
    lastSong string
}

func (n *NotificationService) ShowTrackChange(media *NowPlayingMedia) {
    // Only notify if track actually changed
    if media.Song == n.lastSong {
        return
    }

    // Send notification
    obj := n.conn.Object(
        "org.freedesktop.Notifications",
        "/org/freedesktop/Notifications",
    )

    call := obj.Call(
        "org.freedesktop.Notifications.Notify",
        0,
        "heostui",           // app_name
        uint32(0),           // replaces_id
        "media-playback-start", // icon
        "Now Playing",       // summary
        fmt.Sprintf("%s\n%s - %s", media.Song, media.Artist, media.Album),
        []string{},          // actions
        map[string]dbus.Variant{}, // hints
        int32(5000),         // timeout (5 seconds)
    )
}
```

**Integration:**
```go
// In main.go updateMsg handler:
if m.notifications != nil && msg.media != nil {
    m.notifications.ShowTrackChange(msg.media)
}
```

---

### REST API: Implementation Guide

**Flag:**
```bash
heostui --api              # Enable on :8080
heostui --api-port 9090    # Custom port
```

**Code Structure:**
```go
// api.go
type APIServer struct {
    heos   *HeosClient
    router *http.ServeMux
}

func (a *APIServer) setupRoutes() {
    a.router.HandleFunc("/api/status", a.handleStatus)
    a.router.HandleFunc("/api/nowplaying", a.handleNowPlaying)
    a.router.HandleFunc("/api/play", a.handlePlay)
    a.router.HandleFunc("/api/pause", a.handlePause)
    a.router.HandleFunc("/api/next", a.handleNext)
}

func (a *APIServer) handleNowPlaying(w http.ResponseWriter, r *http.Request) {
    media, err := a.heos.GetNowPlaying()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(media)
}
```

**Client Example:**
```bash
# Control from command line
curl -X POST http://localhost:8080/api/play
curl http://localhost:8080/api/nowplaying | jq .

# Web interface
fetch('/api/play', {method: 'POST'})
  .then(() => fetch('/api/nowplaying'))
  .then(r => r.json())
  .then(data => console.log(data.song));
```

---

### MQTT: Implementation Guide

**Flag:**
```bash
heostui --mqtt-broker tcp://localhost:1883
heostui --mqtt-broker tcp://homeassistant.local:1883
```

**Code Structure:**
```go
// mqtt.go
import mqtt "github.com/eclipse/paho.mqtt.golang"

type MQTTBridge struct {
    client mqtt.Client
    heos   *HeosClient
}

func (m *MQTTBridge) Subscribe() {
    // Subscribe to command topics
    m.client.Subscribe("heostui/command/play", 0, m.handlePlay)
    m.client.Subscribe("heostui/command/pause", 0, m.handlePause)
    m.client.Subscribe("heostui/command/next", 0, m.handleNext)

    // Publish discovery for Home Assistant
    m.publishDiscovery()
}

func (m *MQTTBridge) PublishState(media *NowPlayingMedia, state string) {
    // Publish state updates
    m.client.Publish("heostui/state/playing", 0, false, state == "play")

    trackJSON, _ := json.Marshal(media)
    m.client.Publish("heostui/state/track", 0, true, trackJSON)
}

func (m *MQTTBridge) publishDiscovery() {
    config := map[string]interface{}{
        "name": "HEOS",
        "state_topic": "heostui/state/playing",
        "command_topic": "heostui/command/play",
        // ... more config
    }

    configJSON, _ := json.Marshal(config)
    m.client.Publish(
        "homeassistant/media_player/heostui/config",
        0, true, configJSON,
    )
}
```

---

## Decision Criteria

**Implement D-Bus Notifications if:**
- [x] Using Linux desktop environment
- [x] Want track change feedback
- [x] Low development time available
- [x] Want to enhance current functionality

**Implement REST API if:**
- [ ] Need remote control
- [ ] Planning web interface
- [ ] Want scriptable control
- [ ] Building mobile app

**Implement MQTT if:**
- [ ] Using Home Assistant
- [ ] Home automation integration needed
- [ ] Want pub/sub architecture
- [ ] IoT ecosystem integration

**Implement MPD Protocol if:**
- [ ] Want MPD client compatibility
- [ ] Users request specific MPD clients
- [ ] Have development time (1-2 weeks)
- [ ] Need mature mobile apps

---

## Conclusion

**Immediate Next Steps:**

1. **D-Bus Notifications** (Highest priority)
   - Natural extension of current work
   - Low complexity, high value
   - Improves desktop experience
   - Estimated: 1-2 days

2. **REST API** (High priority)
   - Foundation for web/mobile
   - Enables scripting
   - Medium complexity, high value
   - Estimated: 3-5 days

3. **MQTT** (Medium priority)
   - Home automation integration
   - Complements REST API
   - Medium complexity, high value for HA users
   - Estimated: 3-5 days

**Protocol Stack Evolution:**
```
Current:     HEOS ←→ HeosTUI ←→ MPRIS D-Bus ←→ Desktop
Phase 1:     HEOS ←→ HeosTUI ←→ MPRIS + Notifications ←→ Desktop
Phase 2:     HEOS ←→ HeosTUI ←→ MPRIS + REST + MQTT ←→ Clients
Phase 3:     HEOS ←→ HeosTUI ←→ MPRIS + REST + MQTT + MPD ←→ Ecosystem
```

All protocols can be implemented as optional features (flags) to maintain the simple, monolithic architecture while providing flexibility for different use cases.
