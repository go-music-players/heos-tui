package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// HeosClient represents a connection to a HEOS device
type HeosClient struct {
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

// NowPlayingMedia represents the currently playing media
type NowPlayingMedia struct {
	Type     string `json:"type"`
	Song     string `json:"song"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Station  string `json:"station"`
	ImageURL string `json:"image_url"`
}

// NewHeosClient creates a new HEOS client
func NewHeosClient(host, port, playerID string) *HeosClient {
	return &HeosClient{
		host:     host,
		port:     port,
		playerID: playerID,
	}
}

// Connect establishes a connection to the HEOS device
func (h *HeosClient) Connect() error {
	conn, err := net.DialTimeout("tcp", h.host+":"+h.port, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to HEOS: %w", err)
	}
	h.conn = conn
	return nil
}

// Close closes the connection to the HEOS device
func (h *HeosClient) Close() error {
	if h.conn != nil {
		return h.conn.Close()
	}
	return nil
}

// sendCommand sends a command to the HEOS device and returns the response
func (h *HeosClient) sendCommand(command string) (*HeosResponse, error) {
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
func (h *HeosClient) Play() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=play", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Pause pauses playback
func (h *HeosClient) Pause() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=pause", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Stop stops playback
func (h *HeosClient) Stop() error {
	cmd := fmt.Sprintf("heos://player/set_play_state?pid=%s&state=stop", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Next skips to the next track
func (h *HeosClient) Next() error {
	cmd := fmt.Sprintf("heos://player/play_next?pid=%s", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// Previous goes to the previous track
func (h *HeosClient) Previous() error {
	cmd := fmt.Sprintf("heos://player/play_previous?pid=%s", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// ThumbsUp gives a thumbs up to the current song
func (h *HeosClient) ThumbsUp() error {
	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=11", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// ThumbsDown gives a thumbs down to the current song
func (h *HeosClient) ThumbsDown() error {
	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=12", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// VolumeUp increases volume by 5%
func (h *HeosClient) VolumeUp() error {
	cmd := fmt.Sprintf("heos://player/volume_up?pid=%s&step=5", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// VolumeDown decreases volume by 5%
func (h *HeosClient) VolumeDown() error {
	cmd := fmt.Sprintf("heos://player/volume_down?pid=%s&step=5", h.playerID)
	_, err := h.sendCommand(cmd)
	return err
}

// SetVolume sets the volume to a specific level (0-100)
func (h *HeosClient) SetVolume(level int) error {
	cmd := fmt.Sprintf("heos://player/set_volume?pid=%s&level=%d", h.playerID, level)
	_, err := h.sendCommand(cmd)
	return err
}

// GetPlayState returns the current play state
func (h *HeosClient) GetPlayState() (string, error) {
	cmd := fmt.Sprintf("heos://player/get_play_state?pid=%s", h.playerID)
	resp, err := h.sendCommand(cmd)
	if err != nil {
		return "", err
	}

	// Parse state from message (format: "pid=XXX&state=play")
	// Simple parsing - look for "state=" in the message
	msg := resp.Heos.Message
	stateIdx := len(msg)
	for i := 0; i < len(msg); i++ {
		if i+6 <= len(msg) && msg[i:i+6] == "state=" {
			stateIdx = i + 6
			break
		}
	}

	if stateIdx < len(msg) {
		return msg[stateIdx:], nil
	}

	return "unknown", nil
}

// PlayerInfo represents information about a HEOS player
type PlayerInfo struct {
	Name    string `json:"name"`
	PID     int    `json:"pid"`
	Model   string `json:"model"`
	Version string `json:"version"`
	IP      string `json:"ip"`
	Network string `json:"network"`
}

// GetPlayers returns a list of available HEOS players
func (h *HeosClient) GetPlayers() ([]PlayerInfo, error) {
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

	var players []PlayerInfo
	if err := json.Unmarshal(payloadJSON, &players); err != nil {
		return nil, err
	}

	return players, nil
}

// GetNowPlaying returns information about the currently playing media
func (h *HeosClient) GetNowPlaying() (*NowPlayingMedia, error) {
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

	return &media, nil
}
