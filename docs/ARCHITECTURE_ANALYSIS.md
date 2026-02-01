# Architecture Analysis: Daemon/Client Split

## Current Architecture (Monolithic)

### Components
```
┌─────────────────────────────────────┐
│         heostui (single binary)      │
│  ┌────────────────────────────────┐ │
│  │  TUI (Bubble Tea)              │ │
│  │  - 398 lines (main.go)         │ │
│  │  - User interface              │ │
│  │  - Event handling              │ │
│  └────────────────────────────────┘ │
│  ┌────────────────────────────────┐ │
│  │  MPRIS Server (D-Bus)          │ │
│  │  - 411 lines (mpris.go)        │ │
│  │  - Desktop integration         │ │
│  │  - Media key support           │ │
│  └────────────────────────────────┘ │
│  ┌────────────────────────────────┐ │
│  │  HEOS Client                   │ │
│  │  - 246 lines (heos.go)         │ │
│  │  - Protocol implementation     │ │
│  │  - Network communication       │ │
│  └────────────────────────────────┘ │
│  ┌────────────────────────────────┐ │
│  │  Service Layer                 │ │
│  │  - 128 lines (service/pandora) │ │
│  │  - Music service abstraction   │ │
│  └────────────────────────────────┘ │
└─────────────────────────────────────┘
         ↓ TCP
    HEOS Device
```

**Total:** ~1,183 lines of Go code

### Data Flow
1. User presses key in TUI
2. TUI calls HEOS client method
3. HEOS client sends TCP command to device
4. Response updates TUI state
5. TUI updates MPRIS state

### Lifecycle
- Start: User runs `heostui`
- MPRIS: Available only while TUI running
- Stop: User quits TUI (Ctrl+C or 'q')

---

## Proposed Architecture (Daemon/Client)

### Option A: Full Separation

```
┌──────────────────────────────────────────┐
│      heosd (daemon - background)         │
│  ┌────────────────────────────────────┐ │
│  │  HEOS Client                       │ │
│  │  - Protocol implementation         │ │
│  │  - Connection management           │ │
│  │  - State caching                   │ │
│  └────────────────────────────────────┘ │
│  ┌────────────────────────────────────┐ │
│  │  D-Bus Service (Control API)       │ │
│  │  - org.heostui.Daemon              │ │
│  │  - Playback control methods        │ │
│  │  - State change signals            │ │
│  └────────────────────────────────────┘ │
│  ┌────────────────────────────────────┐ │
│  │  MPRIS Server (Media Player)       │ │
│  │  - org.mpris.MediaPlayer2.heostui  │ │
│  │  - Desktop integration             │ │
│  └────────────────────────────────────┘ │
│  ┌────────────────────────────────────┐ │
│  │  Service Layer                     │ │
│  │  - Music service abstraction       │ │
│  └────────────────────────────────────┘ │
└──────────────────────────────────────────┘
         ↕ D-Bus                ↓ TCP
┌──────────────────────┐   HEOS Device
│  heostui (TUI)       │
│  - Bubble Tea UI     │
│  - D-Bus client      │
│  - No HEOS logic     │
└──────────────────────┘

┌──────────────────────┐
│  heosctl (CLI)       │
│  - Command-line      │
│  - D-Bus client      │
│  - Scripting         │
└──────────────────────┘

┌──────────────────────┐
│  heos-web (future)   │
│  - Web interface     │
│  - HTTP → D-Bus      │
└──────────────────────┘
```

### Option B: Minimal Split (MPRIS-focused)

```
┌──────────────────────────────────────────┐
│      heos-mprisd (MPRIS daemon)          │
│  ┌────────────────────────────────────┐ │
│  │  HEOS Client                       │ │
│  │  - Minimal protocol support        │ │
│  │  - Read-only state monitoring      │ │
│  └────────────────────────────────────┘ │
│  ┌────────────────────────────────────┐ │
│  │  MPRIS Server                      │ │
│  │  - Desktop integration only        │ │
│  └────────────────────────────────────┘ │
└──────────────────────────────────────────┘
                            ↓ TCP
                        HEOS Device
                            ↑
┌──────────────────────────────────────────┐
│      heostui (TUI - unchanged)           │
│  - Direct HEOS connection              │ │
│  - Full control                        │ │
│  - Can run independently               │ │
└──────────────────────────────────────────┘
```

---

## Comparison Matrix

| Aspect | Current (Monolithic) | Option A (Full Daemon) | Option B (MPRIS Daemon) |
|--------|---------------------|----------------------|------------------------|
| **Complexity** | Low ⭐ | High ⭐⭐⭐ | Medium ⭐⭐ |
| **LOC Estimate** | 1,183 | ~2,000+ | ~1,400 |
| **MPRIS Always-On** | ❌ No | ✅ Yes | ✅ Yes |
| **Multiple Clients** | ❌ No | ✅ Yes | ⚠️ Limited |
| **State Sync** | N/A | Complex | Simple |
| **IPC Overhead** | None | D-Bus calls | Minimal |
| **Setup Complexity** | Simple | Systemd service | Systemd service |
| **Single Failure** | Crashes all | Isolated | Isolated |
| **Resource Usage** | 1 process | 2+ processes | 2 processes |
| **Dev Time** | Done | 2-3 weeks | 1 week |

---

## Pros and Cons

### Option A: Full Daemon/Client Split

**Pros:**
- ✅ **MPRIS always available** - Even when TUI closed
- ✅ **Multiple front-ends** - TUI, CLI, web can coexist
- ✅ **State persistence** - Daemon maintains connection
- ✅ **Better separation** - Clean architecture
- ✅ **Fault isolation** - TUI crash doesn't affect MPRIS
- ✅ **Background operation** - Control via keyboard shortcuts only
- ✅ **Scripting support** - CLI tools can control playback
- ✅ **Future extensibility** - Easy to add new clients

**Cons:**
- ❌ **Significantly more complex** - ~70% more code
- ❌ **State synchronization** - Multiple clients need consistent state
- ❌ **Setup overhead** - Systemd service, auto-start config
- ❌ **IPC complexity** - D-Bus service definition and handling
- ❌ **Testing complexity** - Must test daemon + clients
- ❌ **Packaging complexity** - Multiple binaries, service files
- ❌ **Resource overhead** - Always-running daemon
- ❌ **Debugging difficulty** - Multi-process issues

### Option B: MPRIS-Only Daemon

**Pros:**
- ✅ **MPRIS always available** - Main benefit achieved
- ✅ **Simpler than Option A** - Less code, less complexity
- ✅ **TUI independent** - Can still use TUI standalone
- ✅ **Minimal changes** - TUI code mostly unchanged
- ✅ **Incremental approach** - Can evolve to Option A later

**Cons:**
- ⚠️ **Dual connections** - Both daemon and TUI connect to HEOS
- ⚠️ **Limited multi-client** - TUI and MPRIS, but not general-purpose
- ❌ **Still need systemd** - Service management required
- ❌ **Some duplication** - HEOS client code in both binaries

### Current Monolithic

**Pros:**
- ✅ **Simple** - One binary, one process
- ✅ **Easy to understand** - All code in one place
- ✅ **Easy to debug** - Single process
- ✅ **Easy to deploy** - Just copy binary
- ✅ **Low overhead** - No IPC, one process
- ✅ **Already works** - Production ready

**Cons:**
- ❌ **MPRIS ephemeral** - Only available when TUI running
- ❌ **No multi-client** - Can't have TUI + CLI simultaneously
- ❌ **Tight coupling** - All components in one binary

---

## Industry Examples

### Music Player Daemon (MPD)
- **Architecture:** Full daemon/client split
- **Clients:** 100+ clients (ncmpcpp, mpc, Cantata, etc.)
- **Protocol:** Custom TCP protocol
- **Benefits:** Network playback, headless servers, client choice
- **Source:** [MPD Wiki](https://wiki.archlinux.org/title/Music_Player_Daemon), [MPD Documentation](https://mpd.readthedocs.io/en/stable/user.html)

### PulseAudio / PipeWire
- **Architecture:** Sound server daemon + clients
- **Control:** D-Bus for control, sockets for audio
- **Benefits:** Multiple applications, network audio, unified control

### CMUS (Console Music Player)
- **Architecture:** Monolithic (like current HeosTUI)
- **Control:** Single binary, built-in remote control via socket
- **Trade-off:** Simpler but less flexible

---

## Use Case Analysis

### Who Benefits from Daemon Architecture?

**Strong Use Cases:**
1. ✅ **Users who want MPRIS without TUI** - Media keys work always
2. ✅ **Scripting/automation** - Control playback from cron/scripts
3. ✅ **Multiple control methods** - TUI + web + mobile app
4. ✅ **Headless servers** - Run daemon, control remotely
5. ✅ **Integration developers** - Build custom UIs on daemon API

**Weak Use Cases:**
1. ❌ **Casual TUI-only users** - Just want terminal interface
2. ❌ **Simple control** - Occasional playback control
3. ❌ **Single-user, single-interface** - Don't need multiple clients

### Current HeosTUI User Profile
- Primary: TUI users who want keyboard control
- Secondary: Desktop users who want media key integration
- Likely use: Start TUI, control music, close TUI
- Less likely: 24/7 daemon with multiple control interfaces

---

## Recommendation

### **Short Term: Keep Monolithic Architecture** ⭐

**Reasoning:**
1. **Current scope is appropriate** - 1,183 lines is manageable
2. **Primary use case satisfied** - TUI + MPRIS works well
3. **No compelling need yet** - No evidence of multi-client demand
4. **Avoid premature optimization** - Don't add complexity before it's needed
5. **Resource efficient** - Single process when needed, nothing when not

**Improvements to Current:**
- ✅ Add `--daemon` mode to keep running without TUI
- ✅ Add systemd unit file (optional)
- ✅ Document running in tmux/screen for persistence

### **Medium Term: Consider Hybrid Approach**

If user demand shows need for:
- Always-on MPRIS support
- CLI control tools
- Multiple simultaneous interfaces

Then implement **Option B (MPRIS Daemon):**
1. Create `heos-mprisd` - lightweight MPRIS-only daemon
2. Keep `heostui` mostly unchanged
3. Users choose: daemon+TUI or TUI-only

### **Long Term: Full Daemon (If Needed)**

Only if project grows to include:
- Web interface
- Mobile app integration
- Home automation integration
- Multiple concurrent users
- Network-based control

Then implement **Option A (Full Daemon/Client):**
- Complete rewrite as daemon + clients
- D-Bus control API
- Multiple front-end support

---

## Implementation Guidance

### If Proceeding with Option B (MPRIS Daemon)

**Phase 1: Extract HEOS + MPRIS**
```bash
# New structure:
heos-mprisd/
  ├── main.go          # Daemon entrypoint
  ├── heos.go          # Copy from current
  ├── mpris.go         # Copy from current
  └── service.go       # Copy from current

heostui/
  ├── main.go          # TUI only
  ├── heos.go          # Keep for direct control
  └── service.go       # Keep for service detection
```

**Phase 2: Add D-Bus Control API** (optional)
```go
// org.heostui.Control interface
type ControlAPI interface {
    Play() error
    Pause() error
    Next() error
    // etc.
}
```

**Phase 3: Package Management**
```
heostui-core.deb
  ├── /usr/bin/heostui
  └── /usr/bin/heos-mprisd

heostui-daemon.deb (optional)
  └── /etc/systemd/user/heos-mprisd.service
```

### If Staying Monolithic (Recommended)

**Enhancement: Daemon Mode**
```go
// Add flag: --daemon or --mpris-only
func main() {
    daemonMode := flag.Bool("daemon", false, "Run as MPRIS daemon (no TUI)")

    if *daemonMode {
        // Skip TUI, just run MPRIS + polling
        runDaemon(heos, mpris)
    } else {
        // Current behavior
        runTUI(heos, mpris)
    }
}
```

**Enhancement: Systemd Support**
```ini
# ~/.config/systemd/user/heostui-mpris.service
[Unit]
Description=HeosTUI MPRIS Daemon
After=network.target

[Service]
ExecStart=/usr/local/bin/heostui --daemon -ip 10.0.0.82
Restart=on-failure

[Install]
WantedBy=default.target
```

---

## Decision Criteria

Choose **daemon/client** if:
- [ ] Need always-on MPRIS (very important)
- [ ] Want multiple simultaneous control interfaces
- [ ] Plan web/mobile interface
- [ ] Need programmatic control API
- [ ] Have resources for 2-3 weeks development
- [ ] Willing to maintain more complex codebase

Choose **monolithic + daemon mode** if:
- [x] Primary use is TUI with MPRIS
- [x] Want simplicity and maintainability
- [x] Single-user, single-interface use case
- [x] Limited development time
- [x] Prefer shipping features over architecture

Choose **pure monolithic** if:
- [x] TUI-only users
- [ ] Don't care about MPRIS persistence
- [x] Want minimal complexity
- [x] Quick iteration on features

---

## Conclusion

**Current Status:** Monolithic architecture is appropriate for HeosTUI's current scope and user base.

**Recommended Path:**
1. **Now:** Add `--daemon` flag for background MPRIS-only mode
2. **Soon:** Provide systemd unit file as optional install
3. **Later:** Evaluate actual user demand for multi-client architecture
4. **Future:** Consider full daemon split if project scope expands significantly

The current ~1,200 line codebase is clean, maintainable, and serves its purpose well. Adding daemon/client architecture would be premature optimization unless clear user demand emerges.

**Next Steps:**
1. Document daemon mode usage in README
2. Create optional systemd service file
3. Gather user feedback on multi-client needs
4. Revisit architecture decision in 3-6 months
