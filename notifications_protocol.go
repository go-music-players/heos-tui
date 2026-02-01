//go:build linux

package main

import (
	"fmt"

	"github.com/go-music-players/notifications"
	"github.com/stashluk/heostui/backend"
)

// NotificationsProtocol implements Protocol interface using the go-music/notifications library
type NotificationsProtocol struct {
	notifier *notifications.Notifier
}

// NewNotificationsProtocol creates a new notifications protocol handler
func NewNotificationsProtocol() (*NotificationsProtocol, error) {
	opts := notifications.DefaultOptions("HeosTUI")
	notifier, err := notifications.NewNotifier(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create notifier: %w", err)
	}

	return &NotificationsProtocol{
		notifier: notifier,
	}, nil
}

// Name returns the protocol name
func (n *NotificationsProtocol) Name() string {
	return "D-Bus Notifications"
}

// Start initializes the notifications protocol
func (n *NotificationsProtocol) Start() error {
	// Notifier is already initialized and tested in constructor
	return nil
}

// Shutdown closes the notifier
func (n *NotificationsProtocol) Shutdown() error {
	if n.notifier != nil {
		return n.notifier.Close()
	}
	return nil
}

// UpdateState shows a notification when the track changes
func (n *NotificationsProtocol) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	if track == nil {
		return nil
	}

	// Convert backend types to notification types
	info := &notifications.TrackInfo{
		Title:    track.Title,
		Artist:   track.Artist,
		Album:    track.Album,
		Station:  track.Station,
		ImageURL: track.ImageURL,
		Duration: track.Duration,
	}

	var nState notifications.PlaybackState
	switch state {
	case backend.StatePlaying:
		nState = notifications.StatePlaying
	case backend.StatePaused:
		nState = notifications.StatePaused
	case backend.StateStopped:
		nState = notifications.StateStopped
	default:
		nState = notifications.StateStopped
	}

	return n.notifier.Notify(info, nState)
}
