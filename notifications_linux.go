//go:build linux

package main

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

const (
	notificationsInterface = "org.freedesktop.Notifications"
	notificationsPath      = "/org/freedesktop/Notifications"
	notificationTimeout    = int32(5000) // 5 seconds
)

// NotificationService handles desktop notifications via D-Bus
type NotificationService struct {
	conn         *dbus.Conn
	lastSongID   string // Track ID to detect changes
	lastTitle    string // For deduplication
	replaceID    uint32 // Replace previous notification
	enabled      bool
}

// NewNotificationService creates a new notification service
func NewNotificationService() (*NotificationService, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session bus: %w", err)
	}

	return &NotificationService{
		conn:      conn,
		enabled:   true,
		replaceID: 0,
	}, nil
}

// Name returns the protocol name
func (n *NotificationService) Name() string {
	return "D-Bus Notifications"
}

// Start initializes the notification service
func (n *NotificationService) Start() error {
	// Test that notifications are available
	obj := n.conn.Object(notificationsInterface, notificationsPath)
	call := obj.Call(notificationsInterface+".GetCapabilities", 0)
	if call.Err != nil {
		return fmt.Errorf("notifications not available: %w", call.Err)
	}
	return nil
}

// Shutdown closes the D-Bus connection
func (n *NotificationService) Shutdown() error {
	if n.conn != nil {
		return n.conn.Close()
	}
	return nil
}

// UpdateState shows a notification when the track changes
func (n *NotificationService) UpdateState(media *NowPlayingMedia, state string) error {
	if !n.enabled || media == nil {
		return nil
	}

	// Only notify on track changes
	currentID := fmt.Sprintf("%s-%s-%s", media.Song, media.Artist, media.Album)
	if currentID == n.lastSongID {
		return nil
	}

	// Update last song
	n.lastSongID = currentID

	// Don't notify if nothing is playing
	if media.Song == "" && media.Artist == "" {
		return nil
	}

	// Show notification
	return n.showNotification(media)
}

// showNotification displays a desktop notification
func (n *NotificationService) showNotification(media *NowPlayingMedia) error {
	obj := n.conn.Object(notificationsInterface, notificationsPath)

	// Build notification body
	var body string
	if media.Artist != "" && media.Album != "" {
		body = fmt.Sprintf("%s\n%s", media.Artist, media.Album)
	} else if media.Artist != "" {
		body = media.Artist
	} else if media.Station != "" {
		body = media.Station
	} else {
		body = "Now Playing"
	}

	// Notification summary (title)
	summary := media.Song
	if summary == "" {
		summary = "Now Playing"
	}

	// Application name
	appName := "HeosTUI"

	// Icon - use standard media icon
	icon := "media-playback-start"

	// Actions (empty for now - could add skip/pause buttons)
	actions := []string{}

	// Hints (empty for now - could add album art)
	hints := map[string]dbus.Variant{}

	// Call Notify
	call := obj.Call(
		notificationsInterface+".Notify",
		0,
		appName,           // app_name
		n.replaceID,       // replaces_id (0 = new notification, >0 = replace)
		icon,              // app_icon
		summary,           // summary
		body,              // body
		actions,           // actions
		hints,             // hints
		notificationTimeout, // expire_timeout (-1 = default, 0 = never, >0 = milliseconds)
	)

	if call.Err != nil {
		return fmt.Errorf("failed to show notification: %w", call.Err)
	}

	// Store the notification ID so we can replace it next time
	if len(call.Body) > 0 {
		if id, ok := call.Body[0].(uint32); ok {
			n.replaceID = id
		}
	}

	return nil
}

// Enable enables notifications
func (n *NotificationService) Enable() {
	n.enabled = true
}

// Disable disables notifications
func (n *NotificationService) Disable() {
	n.enabled = false
}
