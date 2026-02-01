//go:build linux

package main

import (
	"fmt"

	"github.com/go-music-players/mpris"
	"github.com/stashluk/heostui/backend"
)

// MPRISProtocol implements Protocol interface using the go-music/mpris library
type MPRISProtocol struct {
	server  *mpris.Server
	adapter *MPRISAdapter
}

// NewMPRISProtocol creates a new MPRIS protocol handler
func NewMPRISProtocol(b backend.MusicBackend) (*MPRISProtocol, error) {
	adapter := NewMPRISAdapter(b)

	server, err := mpris.NewServer("heostui", adapter)
	if err != nil {
		return nil, fmt.Errorf("failed to create MPRIS server: %w", err)
	}

	return &MPRISProtocol{
		server:  server,
		adapter: adapter,
	}, nil
}

// Name returns the protocol name
func (m *MPRISProtocol) Name() string {
	return "MPRIS"
}

// Start initializes the MPRIS protocol (already started in constructor)
func (m *MPRISProtocol) Start() error {
	// Server is already registered on D-Bus during NewServer
	// Just do an initial update
	return m.server.Update()
}

// Shutdown closes the MPRIS server
func (m *MPRISProtocol) Shutdown() error {
	if m.server != nil {
		return m.server.Close()
	}
	return nil
}

// UpdateState updates MPRIS with current playback state
func (m *MPRISProtocol) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	// Convert backend types to MPRIS types
	var metadata *mpris.Metadata
	if track != nil {
		metadata = &mpris.Metadata{
			TrackID:  "/org/mpris/MediaPlayer2/track/0",
			Title:    track.Title,
			AlbumArt: track.ImageURL,
			Duration: track.Duration,
		}

		if track.Artist != "" {
			metadata.Artist = []string{track.Artist}
		}
		if track.Album != "" {
			metadata.Album = track.Album
		}
		if track.Station != "" {
			metadata.Comment = []string{track.Station}
		}
	}

	var mprisStatus mpris.PlaybackStatus
	switch state {
	case backend.StatePlaying:
		mprisStatus = mpris.StatusPlaying
	case backend.StatePaused:
		mprisStatus = mpris.StatusPaused
	case backend.StateStopped:
		mprisStatus = mpris.StatusStopped
	default:
		mprisStatus = mpris.StatusStopped
	}

	// Update metadata if we have a track
	if metadata != nil {
		if err := m.server.UpdateMetadata(metadata); err != nil {
			return fmt.Errorf("failed to update metadata: %w", err)
		}
	}

	// Update status if it's not unknown
	if state != backend.StateUnknown {
		if err := m.server.UpdateStatus(mprisStatus); err != nil {
			return fmt.Errorf("failed to update status: %w", err)
		}
	}

	return nil
}
