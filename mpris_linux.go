//go:build linux

package main

import (
	"fmt"
	"sync"

	"github.com/stashluk/heostui/backend"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	mprisInterface       = "org.mpris.MediaPlayer2"
	mprisPlayerInterface = "org.mpris.MediaPlayer2.Player"
	mprisObjectPath      = "/org/mpris/MediaPlayer2"
	mprisBusName         = "org.mpris.MediaPlayer2.heostui"
)

// MPRISServer implements the MPRIS D-Bus interface
type MPRISServer struct {
	backend    backend.MusicBackend
	conn       *dbus.Conn
	props      *prop.Properties
	mu         sync.RWMutex
	metadata   map[string]dbus.Variant
	playState  string
	canControl bool
}

// NewMPRISServer creates a new MPRIS D-Bus server
func NewMPRISServer(b backend.MusicBackend) (*MPRISServer, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session bus: %w", err)
	}

	m := &MPRISServer{
		backend:    b,
		conn:       conn,
		canControl: true,
		metadata:   make(map[string]dbus.Variant),
		playState:  "Stopped",
	}

	// Request bus name
	reply, err := conn.RequestName(mprisBusName, dbus.NameFlagReplaceExisting)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to request bus name: %w", err)
	}

	if reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		return nil, fmt.Errorf("bus name already taken")
	}

	// Export root interface
	err = conn.Export(m, mprisObjectPath, mprisInterface)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export root interface: %w", err)
	}

	// Export player interface
	err = conn.Export(m, mprisObjectPath, mprisPlayerInterface)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export player interface: %w", err)
	}

	// Set up properties
	m.props, err = prop.Export(conn, mprisObjectPath, m.createPropSpec())
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export properties: %w", err)
	}

	// Export introspection
	node := &introspect.Node{
		Name: mprisObjectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name:   mprisInterface,
				Methods: introspect.Methods(m),
				Properties: []introspect.Property{
					{
						Name:   "CanQuit",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanRaise",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "HasTrackList",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "Identity",
						Type:   "s",
						Access: "read",
					},
					{
						Name:   "SupportedUriSchemes",
						Type:   "as",
						Access: "read",
					},
					{
						Name:   "SupportedMimeTypes",
						Type:   "as",
						Access: "read",
					},
				},
			},
			{
				Name:   mprisPlayerInterface,
				Methods: introspect.Methods(m),
				Properties: []introspect.Property{
					{
						Name:   "PlaybackStatus",
						Type:   "s",
						Access: "read",
					},
					{
						Name:   "Metadata",
						Type:   "a{sv}",
						Access: "read",
					},
					{
						Name:   "CanGoNext",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanGoPrevious",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanPlay",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanPause",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanSeek",
						Type:   "b",
						Access: "read",
					},
					{
						Name:   "CanControl",
						Type:   "b",
						Access: "read",
					},
				},
			},
		},
	}

	err = conn.Export(introspect.NewIntrospectable(node), mprisObjectPath, "org.freedesktop.DBus.Introspectable")
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export introspection: %w", err)
	}

	return m, nil
}

// Close closes the MPRIS server
func (m *MPRISServer) Close() error {
	if m.conn != nil {
		m.conn.Close()
	}
	return nil
}

// UpdateMetadata updates the metadata from backend
func (m *MPRISServer) UpdateMetadata(track *backend.TrackInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if track == nil {
		m.metadata = make(map[string]dbus.Variant)
		m.props.SetMust(mprisPlayerInterface, "Metadata", m.metadata)
		return
	}

	m.metadata = map[string]dbus.Variant{
		"mpris:trackid":  dbus.MakeVariant(dbus.ObjectPath("/org/mpris/MediaPlayer2/track/0")),
		"xesam:title":    dbus.MakeVariant(track.Title),
		"xesam:artist":   dbus.MakeVariant([]string{track.Artist}),
		"xesam:album":    dbus.MakeVariant(track.Album),
		"mpris:artUrl":   dbus.MakeVariant(track.ImageURL),
		"xesam:comment":  dbus.MakeVariant([]string{track.Station}),
	}

	m.props.SetMust(mprisPlayerInterface, "Metadata", m.metadata)
}

// UpdatePlaybackStatus updates the playback status
func (m *MPRISServer) UpdatePlaybackStatus(state backend.PlayState) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Convert backend state to MPRIS state
	var mprisState string
	switch state {
	case backend.StatePlaying:
		mprisState = "Playing"
	case backend.StatePaused:
		mprisState = "Paused"
	case backend.StateStopped:
		mprisState = "Stopped"
	default:
		mprisState = "Stopped"
	}

	m.playState = mprisState
	m.props.SetMust(mprisPlayerInterface, "PlaybackStatus", mprisState)
}

// createPropSpec creates the property specification for MPRIS
func (m *MPRISServer) createPropSpec() map[string]map[string]*prop.Prop {
	return map[string]map[string]*prop.Prop{
		mprisInterface: {
			"CanQuit": {
				Value:    true,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanRaise": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"HasTrackList": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"Identity": {
				Value:    "HeosTUI",
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"SupportedUriSchemes": {
				Value:    []string{},
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"SupportedMimeTypes": {
				Value:    []string{},
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
		},
		mprisPlayerInterface: {
			"PlaybackStatus": {
				Value:    "Stopped",
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"Metadata": {
				Value:    m.metadata,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanGoNext": {
				Value:    true,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanGoPrevious": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanPlay": {
				Value:    true,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanPause": {
				Value:    true,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanSeek": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"CanControl": {
				Value:    true,
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
		},
	}
}

// MPRIS Root Interface Methods

// Raise brings the player to the front (not implemented for CLI)
func (m *MPRISServer) Raise() *dbus.Error {
	return nil
}

// Quit quits the player
func (m *MPRISServer) Quit() *dbus.Error {
	// This will be handled by the main application
	return nil
}

// MPRIS Player Interface Methods

// Next skips to the next track
func (m *MPRISServer) Next() *dbus.Error {
	if err := m.backend.Next(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Previous goes to the previous track (support varies by service)
func (m *MPRISServer) Previous() *dbus.Error {
	if err := m.backend.Previous(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Pause pauses playback
func (m *MPRISServer) Pause() *dbus.Error {
	if err := m.backend.Pause(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// PlayPause toggles play/pause
func (m *MPRISServer) PlayPause() *dbus.Error {
	m.mu.RLock()
	state := m.playState
	m.mu.RUnlock()

	if state == "Playing" {
		if err := m.backend.Pause(); err != nil {
			return dbus.MakeFailedError(err)
		}
	} else {
		if err := m.backend.Play(); err != nil {
			return dbus.MakeFailedError(err)
		}
	}
	return nil
}

// Stop stops playback
func (m *MPRISServer) Stop() *dbus.Error {
	if err := m.backend.Stop(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Play starts playback
func (m *MPRISServer) Play() *dbus.Error {
	if err := m.backend.Play(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Seek is not supported
func (m *MPRISServer) Seek(offset int64) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("seek not supported"))
}

// SetPosition is not supported
func (m *MPRISServer) SetPosition(trackID dbus.ObjectPath, position int64) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("set position not supported"))
}

// OpenUri is not supported
func (m *MPRISServer) OpenUri(uri string) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("open uri not supported"))
}

// --- Protocol Interface Implementation ---

// Name returns the protocol name
func (m *MPRISServer) Name() string {
	return "MPRIS"
}

// Start initializes the MPRIS protocol (already done in NewMPRISServer)
func (m *MPRISServer) Start() error {
	// MPRIS is started during construction in NewMPRISServer
	// This is a no-op to satisfy the Protocol interface
	return nil
}

// Shutdown cleanly shuts down the MPRIS protocol
func (m *MPRISServer) Shutdown() error {
	return m.Close()
}

// UpdateState updates MPRIS with current playback state
func (m *MPRISServer) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	if track != nil {
		m.UpdateMetadata(track)
	}
	if state != backend.StateUnknown {
		m.UpdatePlaybackStatus(state)
	}
	return nil
}
