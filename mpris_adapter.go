//go:build linux

package main

import (
	"github.com/go-music-players/mpris"
	"github.com/stashluk/heostui/backend"
)

// MPRISAdapter adapts backend.MusicBackend to mpris.Player interface
type MPRISAdapter struct {
	backend backend.MusicBackend
}

// NewMPRISAdapter creates a new adapter
func NewMPRISAdapter(b backend.MusicBackend) *MPRISAdapter {
	return &MPRISAdapter{backend: b}
}

// Playback control methods

func (a *MPRISAdapter) Play() error {
	return a.backend.Play()
}

func (a *MPRISAdapter) Pause() error {
	return a.backend.Pause()
}

func (a *MPRISAdapter) Stop() error {
	return a.backend.Stop()
}

func (a *MPRISAdapter) Next() error {
	return a.backend.Next()
}

func (a *MPRISAdapter) Previous() error {
	return a.backend.Previous()
}

// State query methods

func (a *MPRISAdapter) GetPlaybackStatus() (mpris.PlaybackStatus, error) {
	state, err := a.backend.GetPlayState()
	if err != nil {
		return mpris.StatusStopped, err
	}

	switch state {
	case backend.StatePlaying:
		return mpris.StatusPlaying, nil
	case backend.StatePaused:
		return mpris.StatusPaused, nil
	case backend.StateStopped:
		return mpris.StatusStopped, nil
	default:
		return mpris.StatusStopped, nil
	}
}

func (a *MPRISAdapter) GetMetadata() (*mpris.Metadata, error) {
	track, err := a.backend.GetNowPlaying()
	if err != nil {
		return nil, err
	}

	if track == nil {
		return nil, nil
	}

	// Build MPRIS metadata from backend TrackInfo
	metadata := &mpris.Metadata{
		TrackID:  "/org/mpris/MediaPlayer2/track/0",
		Title:    track.Title,
		AlbumArt: track.ImageURL,
		Duration: track.Duration,
	}

	// Artist (can be empty for stations)
	if track.Artist != "" {
		metadata.Artist = []string{track.Artist}
	}

	// Album (can be empty for stations)
	if track.Album != "" {
		metadata.Album = track.Album
	}

	// For radio stations, use station name as comment
	if track.Station != "" {
		metadata.Comment = []string{track.Station}
	}

	return metadata, nil
}

// Capability methods

func (a *MPRISAdapter) CanPlay() bool {
	// Play is a required backend method, always supported
	return true
}

func (a *MPRISAdapter) CanPause() bool {
	// Pause is a required backend method, always supported
	return true
}

func (a *MPRISAdapter) CanGoNext() bool {
	// Next is a required backend method, always supported
	return true
}

func (a *MPRISAdapter) CanGoPrevious() bool {
	return a.backend.Capabilities().SupportsPrevious
}

func (a *MPRISAdapter) CanSeek() bool {
	return a.backend.Capabilities().SupportsSeek
}

func (a *MPRISAdapter) CanControl() bool {
	// Basic playback control is always supported
	return true
}
