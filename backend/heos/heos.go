package heos

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/stashluk/heostui/backend"
)

// Backend implements backend.MusicBackend for HEOS devices
type Backend struct {
	host     string
	port     string
	playerID string
	conn     net.Conn
}

// HeosResponse represents the JSON response from HEOS
type HeosResponse struct {
	Heos struct {
		Command string `json:"command"`
		Result  string `json:"result"`
		Message string `json:"message"`
	} `json:"heos"`
	Payload interface{} `json:"payload,omitempty"`
}

// NowPlayingMedia represents the HEOS-specific now playing response
type NowPlayingMedia struct {
	Type     string `json:"type"`
	Song     string `json:"song"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Station  string `json:"station"`
	ImageURL string `json:"image_url"`
}

// HeosPlayerInfo represents HEOS player information
type HeosPlayerInfo struct {
	Name    string `json:"name"`
	PID     int    `json:"pid"`
	Model   string `json:"model"`
	Version string `json:"version"`
	IP      string `json:"ip"`
	Network string `json:"network"`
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

// Capabilities returns HEOS backend capabilities
func (h *Backend) Capabilities() backend.BackendCapabilities {
	return backend.BackendCapabilities{
		SupportsPrevious:  true,
		SupportsSeek:      false, // HEOS doesn't provide seek API
		SupportsVolume:    true,
		SupportsQueue:     false, // Limited queue access in HEOS
		SupportsSearch:    false, // Service-specific, not in HEOS protocol
		SupportsLibrary:   false, // Service-controlled, not HEOS
		SupportsPlaylists: false, // Service-controlled, not HEOS
	}
}

// Connect establishes a connection to the HEOS device
func (h *Backend) Connect() error {
	conn, err := net.DialTimeout("tcp", h.host+":"+h.port, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to HEOS: %w", err)
	}
	h.conn = conn
	return nil
}

// Close closes the connection to the HEOS device
func (h *Backend) Close() error {
	if h.conn != nil {
		return h.conn.Close()
	}
	return nil
}

// SendCommand sends a command to the HEOS device and returns the response (exported for service-specific features)
func (h *Backend) SendCommand(command string) (*HeosResponse, error) {
	return h.sendCommand(command)
}

// sendCommand sends a command to the HEOS device and returns the response (internal)
func (h *Backend) sendCommand(command string) (*HeosResponse, error) {
	if h.conn == nil {
		if err := h.Connect(); err != nil {
			return nil, err
		}
	}

	// Set write deadline
	h.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))

	_, err := fmt.Fprintf(h.conn, "%s\n", command)
	if err != nil {
		h.conn.Close()
		h.conn = nil
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Set read deadline
	h.conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Read response
	reader := bufio.NewReader(h.conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		h.conn.Close()
		h.conn = nil
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response HeosResponse
	if err := json.Unmarshal([]byte(line), &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// Play starts playback
func (h *Backend) Play() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=play", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Pause pauses playback
func (h *Backend) Pause() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=pause", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Stop stops playback
func (h *Backend) Stop() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=stop", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Next skips to the next track
func (h *Backend) Next() error {
	cmd := fmt.Sprintf("heos://player/play_next?pid=%s", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Previous goes to the previous track
func (h *Backend) Previous() error {
	cmd := fmt.Sprintf("heos://player/play_previous?pid=%s", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// VolumeUp increases volume by 5%
func (h *Backend) VolumeUp() error {
	cmd := fmt.Sprintf("heos://player/volume_up?pid=%s&step=5", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// VolumeDown decreases volume by 5%
func (h *Backend) VolumeDown() error {
	cmd := fmt.Sprintf("heos://player/volume_down?pid=%s&step=5", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// SetVolume sets the volume to a specific level (0-100)
func (h *Backend) SetVolume(level int) error {
	cmd := fmt.Sprintf("heos://player/set_volume?pid=%s&level=%d", h.playerID, level)
	_, err := h.sendCommand(cmd)
	return err
}

// GetPlayState returns the current play state
func (h *Backend) GetPlayState() (backend.PlayState, error) {
	cmd := fmt.Sprintf("heos://player/get_play_state?pid=%s", h.playerID)
	resp, err := h.sendCommand(cmd)
	if err != nil {
		return backend.StateUnknown, err
	}

	// Parse state from message (format: "pid=XXX&state=play")
	msg := resp.Heos.Message
	stateIdx := len(msg)
	for i := 0; i < len(msg); i++ {
		if i+6 <= len(msg) && msg[i:i+6] == "state=" {
			stateIdx = i + 6
			break
		}
	}

	if stateIdx < len(msg) {
		state := msg[stateIdx:]
		switch state {
		case "play":
			return backend.StatePlaying, nil
		case "pause":
			return backend.StatePaused, nil
		case "stop":
			return backend.StateStopped, nil
		}
	}

	return backend.StateUnknown, nil
}

// GetNowPlaying returns information about the currently playing media
func (h *Backend) GetNowPlaying() (*backend.TrackInfo, error) {
	cmd := fmt.Sprintf("heos://player/get_now_playing_media?pid=%s", h.playerID)
	resp, err := h.sendCommand(cmd)
	if err != nil {
		return nil, err
	}

	// Parse payload into NowPlayingMedia
	if resp.Payload == nil {
		return nil, fmt.Errorf("no payload in response")
	}

	// Convert payload to JSON and back to struct
	payloadJSON, err := json.Marshal(resp.Payload)
	if err != nil {
		return nil, err
	}

	var media NowPlayingMedia
	if err := json.Unmarshal(payloadJSON, &media); err != nil {
		return nil, err
	}

	// Convert HEOS-specific structure to universal TrackInfo
	return &backend.TrackInfo{
		Type:     media.Type,
		Title:    media.Song,
		Artist:   media.Artist,
		Album:    media.Album,
		Station:  media.Station,
		ImageURL: media.ImageURL,
		Duration: 0, // HEOS doesn't provide duration in this call
		Position: 0, // HEOS doesn't provide position in this call
	}, nil
}

// GetPlayers returns a list of available HEOS players
func (h *Backend) GetPlayers() ([]backend.PlayerInfo, error) {
	resp, err := h.sendCommand("heos://player/get_players")
	if err != nil {
		return nil, err
	}

	// Parse payload
	if resp.Payload == nil {
		return nil, fmt.Errorf("no payload in response")
	}

	payloadJSON, err := json.Marshal(resp.Payload)
	if err != nil {
		return nil, err
	}

	var heosPlayers []HeosPlayerInfo
	if err := json.Unmarshal(payloadJSON, &heosPlayers); err != nil {
		return nil, err
	}

	// Convert HEOS players to universal PlayerInfo
	players := make([]backend.PlayerInfo, len(heosPlayers))
	for i, hp := range heosPlayers {
		players[i] = backend.PlayerInfo{
			Name:    hp.Name,
			ID:      strconv.Itoa(hp.PID),
			Model:   hp.Model,
			Version: hp.Version,
			IP:      hp.IP,
			Network: hp.Network,
		}
	}

	return players, nil
}

// GetPlayerID returns the current player ID
func (h *Backend) GetPlayerID() string {
	return h.playerID
}

// SetPlayerID sets the player ID
func (h *Backend) SetPlayerID(playerID string) {
	h.playerID = playerID
}
