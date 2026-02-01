# TUI Theming and Skinning Analysis

Analysis of HeosTUI's ability to be skinned/themed to match popular terminal music players.

## Current Implementation

### Architecture (Bubble Tea + Lip Gloss)

**main.go View() function:**
```go
func (m model) View() string {
    // Hardcoded styles inline
    titleStyle := lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.Color("#00D9FF")).
        Padding(0, 1)

    infoStyle := lipgloss.NewStyle().
        Padding(1, 2).
        BorderStyle(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.Color("#874BFD"))

    helpStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("#626262")).
        Padding(0, 2)
}
```

**Current Layout:**
```
╔═══════════════════════════════════╗
║ ♪ HeosTUI - HEOS Audio Control   ║
╠═══════════════════════════════════╣
║ ┌───────────────────────────────┐ ║
║ │ Song:    Track Title          │ ║
║ │ Artist:  Artist Name          │ ║
║ │ Album:   Album Name           │ ║
║ │ Station: Station Name         │ ║
║ │                               │ ║
║ │ Service: Pandora              │ ║
║ │ State:   PLAYING              │ ║
║ └───────────────────────────────┘ ║
╠═══════════════════════════════════╣
║ Controls:                         ║
║   Space/p    Play/Pause           ║
║   n          Next track           ║
║   ...                             ║
╚═══════════════════════════════════╝
```

**Limitations:**
- ❌ Styles are hardcoded inline
- ❌ No theme configuration file
- ❌ No way to switch layouts
- ❌ Single-page view only
- ❌ No customization without code changes
- ❌ Fixed color scheme

---

## Popular Terminal Music Players

### 1. ncmpcpp (Most Popular)

**GitHub:** ~2k stars
**Backend:** MPD (Music Player Daemon)
**UI Style:** Multi-pane, highly customizable

**Key Features:**
```
┌─────────────────────────────────────────────────────┐
│ Playlist (Left Pane)    │ Now Playing (Right Pane) │
│                         │                           │
│ 1. Track One           │  Artist: The Beatles      │
│ 2. Track Two [Playing] │  Album:  Abbey Road       │
│ 3. Track Three         │  Title:  Come Together    │
│ 4. Track Four          │  Time:   2:34 / 4:20      │
│                         │                           │
│                         │  [████████░░░░] 60%       │
│                         │                           │
│ Tags | Outputs | Info  │  Volume: ████████░ 80%    │
└─────────────────────────────────────────────────────┘
 Status: Playing | [>] | Shuffle: Off | Repeat: Off
```

**Customization:**
- Config file: `~/.ncmpcpp/config`
- Theming: Colors, borders, progress bars, visualizers
- Layouts: Multiple screens (playlist, browser, search, visualizer)
- Key bindings: Fully customizable

**Example config:**
```
# ~/.ncmpcpp/config
progressbar_look = "━━╸"
song_list_format = "{%a - }{%t}|{$8%f$9}$R{$3(%l)$9}"
song_status_format = "$b{{$8\"%t\"}} $3by {$4%a{ $3in $7%b$3}|$4%f{}}$9"
colors_enabled = yes
main_window_color = cyan
progressbar_color = black:b
statusbar_color = red
```

**Skinning ability:** ✅✅✅✅✅ Excellent
- Full color customization
- Progress bar styles
- Border characters
- Layout switching

---

### 2. cmus (Console Music Player)

**GitHub:** ~5k stars
**UI Style:** Seven views with tree/list navigation

**Key Features:**
```
┌─────────────────────────────────────────────────────┐
│ Library View    │ Queue         │ Browser          │
├─────────────────┴───────────────┴──────────────────┤
│ Artist/Album Tree:                                 │
│  ├─ The Beatles                                    │
│  │  ├─ Abbey Road                                  │
│  │  │  └─ 01. Come Together              [4:20]   │
│  │  └─ Revolver                                    │
│  └─ Pink Floyd                                     │
│                                                     │
├────────────────────────────────────────────────────┤
│ Now Playing: The Beatles - Come Together          │
│ [████████████████████░░░░░] 2:34/4:20 Vol: 80%    │
└────────────────────────────────────────────────────┘
 View 1-7 | :set | :colorscheme | :bind
```

**Customization:**
```
# ~/.config/cmus/rc
colorscheme gruvbox
set format_current= %a - %l - %t%= %y
set format_playlist= %-25%a %3n. %t%= %y %d
set format_title=%a - %l - %t (%y)
```

**Skinning ability:** ✅✅✅✅ Very Good
- Multiple colorschemes included
- Format strings for track display
- Custom key bindings

---

### 3. MOC (Music On Console)

**UI Style:** Two-pane (directory + playlist)

**Key Features:**
```
┌─────────────────────────────────────────────────────┐
│ Directory:           │ Playlist:                    │
│ /music/              │                              │
│  ├─ Beatles/         │ 1. Come Together    [4:20]  │
│  ├─ Floyd/           │ 2. Something        [3:03]  │
│  └─ Jazz/            │ 3. Here Comes...    [3:06]  │
│                      │                              │
├──────────────────────┴──────────────────────────────┤
│ The Beatles - Come Together                        │
│ State: PLAY  Time: 02:34/04:20 [████████░] 60%    │
│ Bitrate: 320kbps  Rate: 44kHz  Vol: 80% STEREO    │
└─────────────────────────────────────────────────────┘
```

**Customization:**
```
# ~/.moc/config
Theme = nightly_theme
FormatString = "%(n)%t"
```

**Skinning ability:** ✅✅✅ Good
- Theme files
- Limited layout customization

---

### 4. musikcube

**GitHub:** ~4k stars
**UI Style:** Modern, colorful TUI

**Key Features:**
```
┌─────────────────────────────────────────────────────┐
│ ┌─ Browse ─────────┐ ┌─ Now Playing ─────────────┐ │
│ │ Albums          │ │ ♫ Come Together           │ │
│ │ Artists         │ │ The Beatles               │ │
│ │ Genres          │ │ Abbey Road (1969)         │ │
│ │ Playlists       │ │                           │ │
│ │ Tracks          │ │ ████████████░░░░░ 02:34   │ │
│ │                 │ │                           │ │
│ └─────────────────┘ │ Volume: ████████░ 80      │ │
│                      └───────────────────────────┘ │
├─────────────────────────────────────────────────────┤
│ [>] Playing | Shuffle: On | Repeat: All           │
└─────────────────────────────────────────────────────┘
```

**Customization:**
- JSON configuration
- Color themes (dark, light, solarized)
- Plugin system

**Skinning ability:** ✅✅✅✅ Very Good
- Full color customization
- Modern Bubble Tea-style architecture
- Clean theme system

---

### 5. spotify-tui (Rust + tui-rs/ratatui)

**GitHub:** ~17k stars
**UI Style:** Spotify-like multi-pane

**Key Features:**
```
┌─────────────────────────────────────────────────────┐
│ Playlists    │ Tracks                │ Now Playing │
│              │                        │             │
│ Daily Mix 1  │ 1. Track One          │ ♫ Song      │
│ Discover     │ 2. Track Two [>]      │ Artist      │
│ Liked Songs  │ 3. Track Three        │ Album       │
│              │                        │             │
│              │                        │ ██████░ 70% │
│              │                        │ Vol: 80     │
├──────────────┴────────────────────────┴─────────────┤
│ Playing: Track Two • Shuffle: On • Repeat: Track   │
└─────────────────────────────────────────────────────┘
```

**Customization:**
- config.yml for themes
- Vim-like key bindings
- Color schemes

**Skinning ability:** ✅✅✅✅ Very Good
- Modern TUI framework (ratatui)
- Clean theme separation

---

## Feature Comparison Matrix

| Feature | ncmpcpp | cmus | MOC | musikcube | spotify-tui | **HeosTUI** |
|---------|:-------:|:----:|:---:|:---------:|:-----------:|:-----------:|
| **Multiple Views** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Progress Bar** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Volume Bar** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Playlist View** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Multi-pane Layout** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Color Themes** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Config File** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Custom Keybinds** | ✅ | ✅ | ✅ | ⚠️ | ✅ | ❌ |
| **Visualizer** | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Tag Editor** | ✅ | ⚠️ | ❌ | ❌ | ❌ | N/A |
| **Search** | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |

---

## Common UI Patterns

### 1. Progress Bar (Universal)

**ncmpcpp style:**
```
[████████████████░░░░░░░░] 2:34 / 4:20
```

**cmus style:**
```
02:34 / 04:20 [▰▰▰▰▰▰▰▰▰▰▰▰▰▰▱▱▱▱▱▱] 60%
```

**musikcube style:**
```
████████████░░░░░ 02:34
```

**HeosTUI:** ❌ Missing

---

### 2. Volume Display

**ncmpcpp:**
```
Volume: ████████░ 80%
```

**cmus:**
```
Vol: 80 [▰▰▰▰▰▰▰▰▱▱]
```

**HeosTUI:** ❌ Missing (only up/down controls)

---

### 3. Status Line

**ncmpcpp:**
```
[>] Playing | Shuffle: Off | Repeat: Off | Volume: 80%
```

**cmus:**
```
Playing "Come Together" by The Beatles [2:34/4:20] 60%
```

**spotify-tui:**
```
Playing: Track Two • Shuffle: On • Repeat: Track
```

**HeosTUI:**
```
Last updated: 15:04:05
```
⚠️ Minimal

---

### 4. Multi-Pane Layouts

**All popular players:**
- Left pane: Library/Playlist browser
- Center pane: Track list
- Right pane: Now playing info / lyrics

**HeosTUI:**
- Single view only
- No panes
- ❌ Cannot browse library (HEOS limitation)

---

## Theming Requirements Analysis

### What HeosTUI Needs for Skinning:

#### 1. Theme Configuration File

**Proposed: `~/.config/heostui/theme.yaml`**
```yaml
theme:
  name: "ncmpcpp"
  colors:
    title: "#00D9FF"
    border: "#874BFD"
    text: "#FFFFFF"
    status: "#FFFF00"
    help: "#626262"
    highlight: "#00FF00"

  borders:
    style: "rounded"  # rounded, thick, double, ascii
    chars:
      horizontal: "─"
      vertical: "│"
      top_left: "┌"
      top_right: "┐"
      bottom_left: "└"
      bottom_right: "┘"

  layout:
    show_border: true
    padding: 2
    compact: false

  progress_bar:
    style: "blocks"  # blocks, ascii, gradient
    filled: "█"
    empty: "░"
    show_time: true

  status_line:
    show_service: true
    show_state: true
    show_time: true
    format: "{artist} - {title} [{state}]"
```

---

#### 2. Multiple Layout Modes

**Proposed layouts:**

**A. Minimal (current):**
```
♪ HeosTUI
┌────────────────────┐
│ Song:   Title      │
│ Artist: Name       │
│ State:  PLAYING    │
└────────────────────┘
```

**B. Standard (ncmpcpp-like):**
```
┌─────────────────────────────────────┐
│ ♪ HeosTUI                           │
├─────────────────────────────────────┤
│ Now Playing:                        │
│   The Beatles - Come Together       │
│   Abbey Road (1969)                 │
│                                     │
│ [████████████░░░░] 02:34 / 04:20   │
│ Volume: ████████░ 80%              │
│                                     │
│ Service: Pandora | State: Playing  │
├─────────────────────────────────────┤
│ Space: Play/Pause | n: Next        │
│ ↑/↓: Volume      | q: Quit         │
└─────────────────────────────────────┘
```

**C. Compact (cmus-like):**
```
The Beatles - Come Together [Pandora]
████████████░░░░░ 02:34/04:20 Vol:80%
[>] PLAYING  Space:Pause n:Next q:Quit
```

**D. Detailed (musikcube-like):**
```
╔═══════════════════════════════════════╗
║         ♪  Now Playing  ♪             ║
╠═══════════════════════════════════════╣
║                                       ║
║  Title:   Come Together               ║
║  Artist:  The Beatles                 ║
║  Album:   Abbey Road                  ║
║  Year:    1969                        ║
║  Station: Classic Rock Radio          ║
║                                       ║
║  ████████████░░░░░░░░ 60%            ║
║  Time: 02:34 / 04:20                 ║
║                                       ║
║  Volume: ████████░ 80                ║
║  Service: Pandora                     ║
║  State: ▶ PLAYING                    ║
║                                       ║
╠═══════════════════════════════════════╣
║ Space: Play/Pause  n: Next  s: Stop  ║
║ ↑/↓: Volume  +/-: Rating  q: Quit    ║
╚═══════════════════════════════════════╝
```

---

#### 3. Pre-Built Themes

**Proposed themes to include:**

**1. Default (current)**
- Cyan/purple colors
- Rounded borders
- Clean and modern

**2. ncmpcpp**
- Green/yellow colors
- Double-line borders
- Progress bars with custom chars
- Status line at bottom

**3. cmus**
- Blue/gray colors
- Tree-like display
- Compact layout

**4. Gruvbox**
```yaml
colors:
  bg: "#282828"
  fg: "#ebdbb2"
  title: "#fabd2f"
  border: "#458588"
  status: "#b8bb26"
  error: "#fb4934"
```

**5. Solarized Dark**
```yaml
colors:
  bg: "#002b36"
  fg: "#839496"
  title: "#268bd2"
  border: "#586e75"
  highlight: "#2aa198"
```

**6. Nord**
```yaml
colors:
  bg: "#2e3440"
  fg: "#d8dee9"
  title: "#88c0d0"
  border: "#5e81ac"
  status: "#a3be8c"
```

**7. Minimal ASCII**
- No colors
- ASCII borders only
- Maximum compatibility

---

## Current Code Analysis

### What Needs Refactoring:

**Current (hardcoded):**
```go
func (m model) View() string {
    titleStyle := lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.Color("#00D9FF")).  // ❌ Hardcoded
        Padding(0, 1)

    infoStyle := lipgloss.NewStyle().
        Padding(1, 2).
        BorderStyle(lipgloss.RoundedBorder()).  // ❌ Hardcoded
        BorderForeground(lipgloss.Color("#874BFD"))  // ❌ Hardcoded
}
```

**Proposed (theme-based):**
```go
// theme.go
type Theme struct {
    Name    string
    Colors  ColorScheme
    Borders BorderStyle
    Layout  LayoutConfig
    Bars    BarStyles
}

type ColorScheme struct {
    Title     lipgloss.Color
    Border    lipgloss.Color
    Text      lipgloss.Color
    Status    lipgloss.Color
    Help      lipgloss.Color
    Highlight lipgloss.Color
    Error     lipgloss.Color
}

type BorderStyle struct {
    Style  lipgloss.Border  // RoundedBorder, ThickBorder, etc.
    Color  lipgloss.Color
}

type LayoutConfig struct {
    Mode       string  // "minimal", "standard", "compact", "detailed"
    ShowBorder bool
    Padding    int
    Width      int
    Height     int
}

type BarStyles struct {
    ProgressBarFilled string  // "█"
    ProgressBarEmpty  string  // "░"
    VolumeBarFilled   string  // "▰"
    VolumeBarEmpty    string  // "▱"
}

// Load theme from config
func LoadTheme(name string) (*Theme, error) {
    // Try user config first
    userConfig := filepath.Join(os.UserConfigDir(), "heostui", "themes", name+".yaml")
    if _, err := os.Stat(userConfig); err == nil {
        return parseThemeFile(userConfig)
    }

    // Fall back to built-in themes
    return getBuiltInTheme(name)
}

// Apply theme to styles
func (t *Theme) TitleStyle() lipgloss.Style {
    return lipgloss.NewStyle().
        Bold(true).
        Foreground(t.Colors.Title).
        Padding(0, t.Layout.Padding)
}

func (t *Theme) InfoStyle() lipgloss.Style {
    return lipgloss.NewStyle().
        Padding(1, t.Layout.Padding).
        BorderStyle(t.Borders.Style).
        BorderForeground(t.Colors.Border)
}
```

**Updated main.go:**
```go
type model struct {
    heos        *HeosClient
    protocols   *ProtocolManager
    service     Service
    theme       *Theme  // ✅ Add theme
    // ...
}

func (m model) View() string {
    if m.quitting {
        return "Goodbye!\n"
    }

    // Use theme-based renderer
    switch m.theme.Layout.Mode {
    case "minimal":
        return m.renderMinimal()
    case "standard":
        return m.renderStandard()
    case "compact":
        return m.renderCompact()
    case "detailed":
        return m.renderDetailed()
    default:
        return m.renderStandard()
    }
}

func (m model) renderStandard() string {
    var s strings.Builder

    // Use theme styles instead of hardcoded
    s.WriteString(m.theme.TitleStyle().Render("♪ HeosTUI"))
    s.WriteString("\n\n")

    // Render progress bar if available
    if m.nowPlaying != nil {
        s.WriteString(m.renderProgressBar())
        s.WriteString(m.renderVolumeBar())
    }

    // ... rest of rendering with theme styles
    return s.String()
}

func (m model) renderProgressBar() string {
    // Get current position from HEOS (if available)
    // For now, we don't have position info from HEOS
    // This would require additional HEOS API calls

    // Placeholder for future implementation
    return ""
}
```

---

## Missing Features Analysis

### Critical for Popular Player Look:

**1. Progress Bar** ❌
- Requires: Track position from HEOS API
- Current: We only poll "now playing" metadata
- **Challenge:** HEOS might not provide position info for all services

**2. Volume Display** ❌
- Requires: Get volume level from HEOS
- Current: We only have volume up/down commands
- **Challenge:** Need to add GetVolume() to heos.go

**3. Playback State Icons** ⚠️
- Current: Text "PLAYING" / "PAUSED"
- Popular: Icons like ▶ ⏸ ⏹ ⏭
- **Easy fix:** Just change the display

**4. Multi-View** ❌
- Current: Single page
- Popular: Multiple tabs/views
- **Challenge:** HEOS is remote playback, we can't browse local library
- **Limitation:** This is a fundamental difference

**5. Playlist Management** ❌
- Popular: Browse, add, remove tracks
- HEOS: Playback is controlled by service (Pandora, Spotify, etc.)
- **Limitation:** Not possible with HEOS architecture

---

## Architectural Recommendations

### Phase 1: Theme System (Essential)

**1. Create theme.go:**
```go
package main

type Theme struct {
    Name    string
    Colors  ColorScheme
    Borders BorderStyle
    Layout  LayoutConfig
}

func LoadTheme(name string) (*Theme, error)
func (t *Theme) TitleStyle() lipgloss.Style
func (t *Theme) InfoStyle() lipgloss.Style
func (t *Theme) StatusStyle() lipgloss.Style
func (t *Theme) HelpStyle() lipgloss.Style
```

**2. Create config.go:**
```go
package main

type Config struct {
    Theme      string
    Layout     string
    Keybindings map[string]string
}

func LoadConfig() (*Config, error)
func DefaultConfig() *Config
```

**3. Built-in themes:**
```
themes/
  ├── default.go
  ├── ncmpcpp.go
  ├── cmus.go
  ├── gruvbox.go
  ├── solarized.go
  └── nord.go
```

---

### Phase 2: Enhanced Display (Medium Priority)

**1. Add progress bar support:**
```go
// heos.go
func (h *HeosClient) GetPlayerState() (*PlayerState, error) {
    // New API call to get:
    // - Current position
    // - Track duration
    // - Volume level
    // - Shuffle/repeat state
}

type PlayerState struct {
    Position   time.Duration
    Duration   time.Duration
    Volume     int  // 0-100
    ShuffleOn  bool
    RepeatMode string  // "off", "all", "one"
}
```

**2. Add progress bar renderer:**
```go
func (m model) renderProgressBar() string {
    if m.playerState == nil {
        return ""
    }

    width := 40
    filled := int(float64(width) * float64(m.playerState.Position) / float64(m.playerState.Duration))

    bar := strings.Repeat(m.theme.Bars.ProgressBarFilled, filled) +
           strings.Repeat(m.theme.Bars.ProgressBarEmpty, width-filled)

    timeStr := fmt.Sprintf("%s / %s",
        formatDuration(m.playerState.Position),
        formatDuration(m.playerState.Duration))

    return fmt.Sprintf("[%s] %s", bar, timeStr)
}
```

**3. Add volume bar:**
```go
func (m model) renderVolumeBar() string {
    if m.playerState == nil {
        return ""
    }

    width := 10
    filled := m.playerState.Volume / 10  // 0-100 -> 0-10

    bar := strings.Repeat(m.theme.Bars.VolumeBarFilled, filled) +
           strings.Repeat(m.theme.Bars.VolumeBarEmpty, width-filled)

    return fmt.Sprintf("Volume: [%s] %d%%", bar, m.playerState.Volume)
}
```

---

### Phase 3: Layout Modes (Lower Priority)

**Multiple rendering modes:**
```go
// views/minimal.go
func RenderMinimalView(m model) string

// views/standard.go
func RenderStandardView(m model) string

// views/compact.go
func RenderCompactView(m model) string

// views/detailed.go
func RenderDetailedView(m model) string
```

---

### Phase 4: Key Binding Customization (Optional)

**Allow users to customize keys:**
```yaml
# ~/.config/heostui/config.yaml
keybindings:
  play_pause: "space,p,P"
  next: "n,>"
  previous: "N,<"
  volume_up: "up,k,+"
  volume_down: "down,j,-"
  quit: "q,Q"
  refresh: "r,R"
  toggle_theme: "t"
  toggle_layout: "l"
```

---

## Feasibility Assessment

### ✅ Easy to Implement (Phase 1)

**Estimated time: 1-2 days**

1. **Theme system:**
   - Extract colors to struct
   - Load from YAML config
   - 5-6 built-in themes
   - ~200-300 lines of code

2. **Config file support:**
   - ~/.config/heostui/config.yaml
   - Theme selection
   - Layout mode selection
   - ~100 lines of code

**Benefit:** ✅✅✅✅ High
- Users can customize colors immediately
- Matches look of other players
- Easy user adoption

---

### ⚠️ Medium Complexity (Phase 2)

**Estimated time: 2-3 days**

1. **Progress bar:**
   - Need to investigate HEOS API for position data
   - May not be available for all services
   - Fallback: "Unknown position"

2. **Volume display:**
   - Add GetVolume() to HEOS client
   - Should be straightforward

3. **Multiple layouts:**
   - 3-4 different view renderers
   - Switch via config or runtime key
   - ~300-400 lines of code

**Benefit:** ✅✅✅ Medium-High
- More feature-complete
- Matches ncmpcpp/cmus better

---

### ❌ Difficult/Impossible (HEOS Limitations)

**Not feasible:**

1. **Library browsing:**
   - HEOS doesn't expose library API
   - Music is managed by streaming services
   - Would need service-specific API keys

2. **Playlist management:**
   - HEOS playlists are service-specific
   - Cannot create/edit from HEOS CLI protocol

3. **Track search:**
   - Service-dependent
   - Not exposed via HEOS protocol

4. **Visualizer:**
   - Would need audio stream access
   - HEOS streams to device, not to client

**Workaround:**
- Focus on playback control
- Accept that HeosTUI is a "remote control" not a "player"
- This is a fundamental architectural difference

---

## Comparison: HeosTUI vs Others

| Aspect | ncmpcpp | cmus | HeosTUI |
|--------|---------|------|---------|
| **Architecture** | Local player (MPD) | Local player | Remote control |
| **Library** | ✅ Full access | ✅ Full access | ❌ Service-controlled |
| **Playback** | ✅ Direct | ✅ Direct | ⚠️ Via HEOS device |
| **Progress** | ✅ Real-time | ✅ Real-time | ⚠️ Polling (if available) |
| **Theming** | ✅ Extensive | ✅ Good | ❌ None (yet) |
| **Use Case** | Local library | Local library | Streaming services |

**Fundamental difference:**
- ncmpcpp/cmus: **Music player** (controls playback directly)
- HeosTUI: **Remote control** (controls another device)

**Implications:**
- ✅ Can match visual style
- ⚠️ Cannot match all features (library browsing, playlist editing)
- ✅ Can add progress bars (if HEOS provides data)
- ✅ Can add volume bars
- ✅ Can add themes and layouts

---

## Recommendations

### Immediate (High ROI):

**1. Implement theme system (Phase 1)**
```bash
Priority: ★★★★★
Effort: Low (1-2 days)
Impact: High (users can customize immediately)
```

**2. Add 5-6 pre-built themes:**
- Default (current)
- ncmpcpp-inspired
- cmus-inspired
- Gruvbox
- Solarized
- Nord

**3. Create config file support:**
```yaml
# ~/.config/heostui/config.yaml
theme: ncmpcpp
layout: standard
```

---

### Medium-term (Good UX):

**4. Add progress bar (if HEOS supports it)**
```bash
Priority: ★★★★☆
Effort: Medium (2-3 days)
Impact: Medium (better visual feedback)
```

**5. Add volume display:**
```bash
Priority: ★★★★☆
Effort: Low (few hours)
Impact: Medium (useful info)
```

**6. Multiple layout modes:**
- Minimal (current)
- Standard (ncmpcpp-like)
- Compact (cmus-like)
- Detailed

---

### Lower priority (Nice-to-have):

**7. Custom key bindings**
**8. Status line customization**
**9. Format strings for track display**

---

## Conclusion

### Can HeosTUI be skinned like popular players?

**✅ Yes, visually:** Colors, borders, layouts can be themed

**⚠️ Partially, functionally:** Progress bars and volume display can be added if HEOS API supports it

**❌ No, architecturally:** Library browsing and playlist management are impossible (HEOS limitation)

### Recommended Approach:

**1. Focus on what's possible:**
- ✅ Theme system (colors, borders, styles)
- ✅ Multiple layout modes
- ✅ Progress/volume bars (if data available)
- ✅ Icon-based status (▶ ⏸ ⏹)

**2. Accept limitations:**
- Remote control vs local player
- No library browsing
- No playlist editing
- Service-dependent features

**3. Differentiate:**
- Market as "ncmpcpp-inspired remote control for HEOS"
- Emphasize streaming service support
- Clean, themeable TUI for network audio

**4. Implementation priority:**
```
Phase 1: Theme system           [1-2 days] ✅ Do now
Phase 2: Progress/volume bars   [2-3 days] ✅ High value
Phase 3: Layout modes           [2-3 days] ⚠️ Medium value
Phase 4: Key binding config     [1-2 days] ⚠️ Nice to have
```

**Total effort for Phase 1+2:** ~1 week of work
**Resulting capabilities:** 80% visual parity with popular players

The theme system would make HeosTUI much more attractive to terminal music player enthusiasts while respecting the HEOS architectural constraints.
