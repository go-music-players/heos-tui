package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/stashluk/heostui/backend"
	"github.com/stashluk/heostui/backend/heos"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Version information (set by goreleaser)
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const (
	defaultPort    = "1255"
	refreshRate    = 5 * time.Second
)

// Config holds the application configuration
type Config struct {
	// Connection settings
	HeosIP   string
	HeosPort string
	PlayerID string
	Discover bool

	// Operation mode
	DaemonMode bool

	// Protocol settings
	EnableMPRIS         bool
	EnableNotifications bool
	EnableHTTPAPI       bool
	HTTPAPIPort         int
	EnableMQTT          bool
	MQTTBroker          string
}

type tickMsg time.Time
type updateMsg struct {
	track *backend.TrackInfo
	state backend.PlayState
	err   error
}

type model struct {
	backend     backend.MusicBackend
	protocols   *ProtocolManager
	service     Service
	nowPlaying  *backend.TrackInfo
	playState   backend.PlayState
	lastUpdate  time.Time
	err         error
	statusMsg   string
	quitting    bool
}

func initialModel(b backend.MusicBackend, protocols *ProtocolManager) model {
	return model{
		backend:    b,
		protocols:  protocols,
		service:    NewGenericService("Unknown"),
		statusMsg:  fmt.Sprintf("Connecting to %s...", b.Name()),
		nowPlaying: nil,
		playState:  backend.StateUnknown,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		updateInfo(m.backend),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshRate, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func updateInfo(b backend.MusicBackend) tea.Cmd {
	return func() tea.Msg {
		track, err := b.GetNowPlaying()
		if err != nil {
			return updateMsg{err: err}
		}

		state, err := b.GetPlayState()
		if err != nil {
			return updateMsg{track: track, err: err}
		}

		return updateMsg{
			track: track,
			state: state,
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case updateMsg:
		if msg.err != nil {
			m.err = msg.err
			m.statusMsg = fmt.Sprintf("Error: %v", msg.err)
		} else {
			m.nowPlaying = msg.track
			m.playState = msg.state
			m.lastUpdate = time.Now()
			m.err = nil
			m.statusMsg = ""

			// Detect and update service based on now playing track
			if msg.track != nil {
				newService := DetectService(msg.track)
				if newService.Name() != m.service.Name() {
					m.service = newService
					m.statusMsg = fmt.Sprintf("Service: %s", m.service.Name())
				}
			}

			// Update all protocols
			if m.protocols != nil {
				m.protocols.UpdateState(msg.track, msg.state)
			}
		}
		return m, nil

	case tickMsg:
		return m, tea.Batch(
			tickCmd(),
			updateInfo(m.backend),
		)
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var err error

	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit

	case " ", "p":
		if m.playState == backend.StatePlaying {
			err = m.backend.Pause()
			m.statusMsg = "Pausing..."
		} else {
			err = m.backend.Play()
			m.statusMsg = "Playing..."
		}
		cmd = updateInfo(m.backend)

	case "n":
		err = m.backend.Next()
		m.statusMsg = "Next track..."
		cmd = tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
			return updateInfo(m.backend)()
		})

	case "s":
		err = m.backend.Stop()
		m.statusMsg = "Stopped"
		cmd = updateInfo(m.backend)

	case "+", "=":
		if m.service.SupportsFeature(FeatureThumbsUp) {
			err = m.service.ThumbsUp(m.backend)
			m.statusMsg = "Thumbs up!"
		} else {
			m.statusMsg = fmt.Sprintf("Thumbs up not supported by %s", m.service.Name())
		}

	case "-":
		if m.service.SupportsFeature(FeatureThumbsDown) {
			err = m.service.ThumbsDown(m.backend)
			m.statusMsg = "Thumbs down!"
		} else {
			m.statusMsg = fmt.Sprintf("Thumbs down not supported by %s", m.service.Name())
		}

	case "up", "k":
		err = m.backend.VolumeUp()
		m.statusMsg = "Volume up"

	case "down", "j":
		err = m.backend.VolumeDown()
		m.statusMsg = "Volume down"

	case "r":
		m.statusMsg = "Refreshing..."
		cmd = updateInfo(m.backend)
	}

	if err != nil {
		m.err = err
		m.statusMsg = fmt.Sprintf("Error: %v", err)
	}

	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var s strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00D9FF")).
		Padding(0, 1)

	s.WriteString(titleStyle.Render(fmt.Sprintf("♪ HeosTUI - %s Audio Control", m.backend.Name())))
	s.WriteString("\n\n")

	// Now Playing Info
	if m.nowPlaying != nil {
		infoStyle := lipgloss.NewStyle().
			Padding(1, 2).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#874BFD"))

		info := fmt.Sprintf(
			"Song:    %s\nArtist:  %s\nAlbum:   %s\nStation: %s\n\nService: %s\nState:   %s",
			m.nowPlaying.Title,
			m.nowPlaying.Artist,
			m.nowPlaying.Album,
			m.nowPlaying.Station,
			m.service.Name(),
			strings.ToUpper(string(m.playState)),
		)

		s.WriteString(infoStyle.Render(info))
		s.WriteString("\n\n")
	} else {
		s.WriteString("  No media playing\n\n")
	}

	// Status message
	if m.statusMsg != "" {
		statusStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFF00")).
			Padding(0, 2)
		s.WriteString(statusStyle.Render(m.statusMsg))
		s.WriteString("\n\n")
	}

	// Controls help
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Padding(0, 2)

	help := `Controls:
  Space/p    Play/Pause       n    Next track
  +          Thumbs up        -    Thumbs down
  ↑/k        Volume up        ↓/j  Volume down
  s          Stop             r    Refresh
  q          Quit`

	s.WriteString(helpStyle.Render(help))

	// Last update time
	if !m.lastUpdate.IsZero() {
		updateInfo := fmt.Sprintf("\n\nLast updated: %s", m.lastUpdate.Format("15:04:05"))
		s.WriteString(helpStyle.Render(updateInfo))
	}

	return s.String()
}

func discoverHEOS() (*Config, error) {
	fmt.Println("Discovering HEOS devices on the network...")
	fmt.Println("Trying to connect to 10.0.0.82...")

	// Try to connect to get player info
	client := heos.NewBackend("10.0.0.82", defaultPort, "")

	// Get players
	players, err := client.GetPlayers()
	if err != nil {
		return nil, fmt.Errorf("failed to discover HEOS devices: %w", err)
	}

	if len(players) == 0 {
		return nil, fmt.Errorf("no HEOS players found")
	}

	// Use the first player found
	player := players[0]
	fmt.Printf("Found: %s (ID: %s) at %s\n", player.Name, player.ID, player.IP)

	if len(players) > 1 {
		fmt.Printf("Note: %d additional player(s) found. Use -player flag to specify a different player.\n", len(players)-1)
		for i, p := range players[1:] {
			fmt.Printf("  %d. %s (ID: %s) at %s\n", i+2, p.Name, p.ID, p.IP)
		}
	}

	return &Config{
		HeosIP:   player.IP,
		HeosPort: defaultPort,
		PlayerID: player.ID,
	}, nil
}

func parseFlags() *Config {
	config := &Config{
		// Enable MPRIS by default
		EnableMPRIS:    true,
		HTTPAPIPort:    8080,
		MQTTBroker:     "tcp://localhost:1883",
	}

	// Version flag
	showVersion := flag.Bool("version", false, "Show version information")
	flag.BoolVar(showVersion, "v", false, "Show version information (shorthand)")

	// Connection flags
	flag.StringVar(&config.HeosIP, "ip", "", "HEOS device IP address")
	flag.StringVar(&config.HeosIP, "i", "", "HEOS device IP address (shorthand)")
	flag.StringVar(&config.HeosPort, "port", defaultPort, "HEOS port")
	flag.StringVar(&config.HeosPort, "p", defaultPort, "HEOS port (shorthand)")
	flag.StringVar(&config.PlayerID, "player", "", "HEOS player ID")
	flag.BoolVar(&config.Discover, "discover", false, "Auto-discover HEOS devices")
	flag.BoolVar(&config.Discover, "d", false, "Auto-discover HEOS devices (shorthand)")

	// Operation mode
	flag.BoolVar(&config.DaemonMode, "daemon", false, "Run as background daemon (no TUI)")

	// Protocol flags
	flag.BoolVar(&config.EnableMPRIS, "mpris", true, "Enable MPRIS D-Bus interface (default: true)")
	flag.BoolVar(&config.EnableNotifications, "notifications", false, "Enable desktop notifications")
	flag.BoolVar(&config.EnableHTTPAPI, "api", false, "Enable REST HTTP API")
	flag.IntVar(&config.HTTPAPIPort, "api-port", 8080, "HTTP API port")
	flag.BoolVar(&config.EnableMQTT, "mqtt", false, "Enable MQTT bridge")
	flag.StringVar(&config.MQTTBroker, "mqtt-broker", "tcp://localhost:1883", "MQTT broker URL")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "HeosTUI - HEOS Audio Controller\n\n")
		fmt.Fprintf(os.Stderr, "A terminal UI for controlling music playback on HEOS-enabled devices.\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -ip 10.0.0.82\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -ip 10.0.0.82 -player 1227816145\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --discover\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -ip 10.0.0.82 --notifications    # Enable track change notifications\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --daemon -ip 10.0.0.82           # Run as background daemon\n", os.Args[0])
	}

	flag.Parse()

	// Handle version flag
	if *showVersion {
		fmt.Printf("heostui version %s\n", version)
		fmt.Printf("  commit: %s\n", commit)
		fmt.Printf("  built:  %s\n", date)
		os.Exit(0)
	}

	return config
}

func main() {
	// Parse command line flags
	config := parseFlags()

	// Auto-discover if requested or no IP provided
	if config.Discover || config.HeosIP == "" {
		discovered, err := discoverHEOS()
		if err != nil {
			fmt.Printf("Discovery failed: %v\n", err)
			fmt.Println("Please specify HEOS IP address with -ip flag")
			os.Exit(1)
		}
		// Only update network settings, preserve other config flags
		config.HeosIP = discovered.HeosIP
		config.HeosPort = discovered.HeosPort
		config.PlayerID = discovered.PlayerID
	}

	// Validate configuration
	if config.HeosIP == "" {
		fmt.Println("Error: HEOS IP address is required")
		fmt.Println("Use -ip <address> or --discover")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Connecting to HEOS at %s:%s\n", config.HeosIP, config.HeosPort)
	if config.PlayerID != "" {
		fmt.Printf("Using player ID: %s\n", config.PlayerID)
	}

	// Create HEOS backend
	heosBackend := heos.NewBackend(config.HeosIP, config.HeosPort, config.PlayerID)

	// If no player ID specified, try to get the first available player
	if config.PlayerID == "" {
		fmt.Println("Auto-detecting player ID...")
		players, err := heosBackend.GetPlayers()
		if err == nil && len(players) > 0 {
			config.PlayerID = players[0].ID
			heosBackend.SetPlayerID(config.PlayerID)
			fmt.Printf("Using player: %s (ID: %s)\n", players[0].Name, config.PlayerID)
		} else {
			fmt.Println("Warning: Could not auto-detect player ID")
		}
	}

	// Use the backend interface
	var musicBackend backend.MusicBackend = heosBackend

	// Create protocol manager
	protocols := NewProtocolManager()
	defer protocols.ShutdownAll()

	// Register enabled protocols
	var hasProtocols bool

	// MPRIS (enabled by default on Linux)
	if config.EnableMPRIS {
		mpris, err := NewMPRISProtocol(musicBackend)
		if err != nil {
			// MPRIS not available (non-Linux platforms or D-Bus issues)
			fmt.Printf("Note: %v\n", err)
			if config.DaemonMode {
				fmt.Println("Tip: Enable --api or --mqtt for daemon mode on this platform")
			} else {
				fmt.Println("TUI mode will work normally")
			}
		} else {
			protocols.Register(mpris)
			fmt.Println("✓ MPRIS D-Bus interface registered")
			hasProtocols = true
		}
	}

	// D-Bus Notifications (Linux only)
	if config.EnableNotifications {
		notifications, err := NewNotificationsProtocol()
		if err != nil {
			fmt.Printf("Note: %v\n", err)
		} else {
			protocols.Register(notifications)
			fmt.Println("✓ D-Bus Notifications enabled")
			hasProtocols = true
		}
	}

	// TODO: Register other protocols here
	// - HTTP API
	// - MQTT

	// Check if daemon mode has at least one protocol
	if config.DaemonMode && !hasProtocols {
		fmt.Println("Error: Daemon mode requires at least one protocol to be enabled")
		os.Exit(1)
	}

	// Run in daemon mode or TUI mode
	if config.DaemonMode {
		daemon := NewDaemonMode(musicBackend, protocols)
		if err := daemon.Run(); err != nil {
			fmt.Printf("Error running daemon: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Run TUI
		p := tea.NewProgram(initialModel(musicBackend, protocols))
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running program: %v\n", err)
			os.Exit(1)
		}
	}
}
