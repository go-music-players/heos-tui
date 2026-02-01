# GitHub Topics for HeosTUI

This repository should have the following topics/tags added for optimal discoverability.

## How to Add Topics

### Option 1: GitHub Web UI (Easiest)
1. Go to https://github.com/stashluk/heostui
2. Click the ⚙️ gear icon next to "About" (top right)
3. In the "Topics" field, add the tags below (one at a time or comma-separated)
4. Click "Save changes"

### Option 2: GitHub CLI
```bash
gh repo edit stashluk/heostui --add-topic "heos,terminal-music-player,tui,mpris,golang,bubbletea,music-controller,linux,denon,marantz,dbus,cli,audio-controller,home-audio,pandora,desktop-integration,network-audio,receiver-control,media-player,terminal-ui"
```

## Recommended Topics (20 tags)

### Essential (Priority 1)
Copy these first - most critical for discoverability:
```
heos
terminal-music-player
tui
mpris
golang
bubbletea
music-controller
linux
```

### Highly Recommended (Priority 2)
Add these next for hardware/platform visibility:
```
denon
marantz
dbus
cli
audio-controller
home-audio
```

### Optional (Priority 3)
Add if space allows (GitHub supports up to 20):
```
pandora
desktop-integration
network-audio
receiver-control
media-player
terminal-ui
```

## All Topics (Copy/Paste)

For easy copy/paste into GitHub UI, here's the complete comma-separated list:

```
heos, terminal-music-player, tui, mpris, golang, bubbletea, music-controller, linux, denon, marantz, dbus, cli, audio-controller, home-audio, pandora, desktop-integration, network-audio, receiver-control, media-player, terminal-ui
```

## Topic Rationale

| Topic | Why Include | Search Volume |
|-------|-------------|---------------|
| heos | Unique protocol - critical for HEOS users | Low but targeted |
| terminal-music-player | Standard topic, 100+ repos | High |
| tui | Widely searched term | Very High |
| mpris | Linux desktop integration | Medium |
| golang | Language discoverability | Very High |
| bubbletea | Framework users | Medium |
| music-controller | Accurate description | Medium |
| linux | Platform requirement | Very High |
| denon | Hardware brand | Medium |
| marantz | Hardware brand | Low-Medium |
| dbus | Technical implementation | Medium |
| cli | Command-line users | High |
| audio-controller | Alternative descriptor | Low-Medium |
| home-audio | Use case category | Medium |
| pandora | Tested service | Medium |
| desktop-integration | MPRIS benefit | Low-Medium |
| network-audio | Technical category | Low |
| receiver-control | Specific use case | Low |
| media-player | Broader category | High |
| terminal-ui | TUI alternative | Medium |

## Notes

- GitHub limits repositories to 20 topics maximum
- Topics are case-insensitive but displayed in lowercase
- Multi-word topics use hyphens (e.g., `terminal-music-player`)
- Topics help with GitHub search and discovery
- They appear on the repository page and in search results
