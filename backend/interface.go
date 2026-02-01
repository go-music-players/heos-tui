package backend

import "time"

// MusicBackend represents any music playback backend (HEOS, Subsonic, MPD, etc.)
type MusicBackend interface {
	// Connection management
	Connect() error
	Close() error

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

	// State queries
	GetPlayState() (PlayState, error)
	GetNowPlaying() (*TrackInfo, error)
	GetPlayers() ([]PlayerInfo, error)

	// Backend information
	Name() string
	Capabilities() BackendCapabilities
}

// TrackInfo represents universal track metadata across all backends
type TrackInfo struct {
	Type     string        // "song", "station", "podcast", etc.
	Title    string        // Song title
	Artist   string        // Artist name
	Album    string        // Album name
	Station  string        // Station name (for radio/streaming)
	ImageURL string        // Album art or station logo URL
	Duration time.Duration // Total track duration (0 if unknown)
	Position time.Duration // Current playback position (0 if unknown)
}

// PlayState represents the current playback state
type PlayState string

const (
	StatePlaying PlayState = "play"
	StatePaused  PlayState = "pause"
	StateStopped PlayState = "stop"
	StateUnknown PlayState = "unknown"
)

// PlayerInfo represents information about a player/device
type PlayerInfo struct {
	Name    string // Player name
	ID      string // Player ID
	Model   string // Device model
	Version string // Software version
	IP      string // IP address
	Network string // Network name
}

// BackendCapabilities describes what features a backend supports
type BackendCapabilities struct {
	SupportsPrevious bool // Can go to previous track
	SupportsSeek     bool // Can seek within track
	SupportsVolume   bool // Can control volume
	SupportsQueue    bool // Can manage playback queue
	SupportsSearch   bool // Can search library
	SupportsLibrary  bool // Has browseable library
	SupportsPlaylists bool // Can manage playlists
}
