package main

import (
	"fmt"
	"time"

	"github.com/stashluk/heostui/backend"
)

// DaemonMode runs heostui as a background daemon
type DaemonMode struct {
	backend   backend.MusicBackend
	protocols *ProtocolManager
	service   Service
}

// NewDaemonMode creates a new daemon mode instance
func NewDaemonMode(b backend.MusicBackend, protocols *ProtocolManager) *DaemonMode {
	return &DaemonMode{
		backend:   b,
		protocols: protocols,
		service:   NewGenericService("Unknown"),
	}
}

// Run starts the daemon and polls for state updates
func (d *DaemonMode) Run() error {
	fmt.Println("Running in daemon mode")
	fmt.Printf("Enabled protocols: %v\n", d.protocols.List())
	fmt.Println("Press Ctrl+C to stop")

	// Start all protocols
	if err := d.protocols.StartAll(); err != nil {
		return fmt.Errorf("failed to start protocols: %w", err)
	}

	// Poll for updates periodically
	ticker := time.NewTicker(refreshRate)
	defer ticker.Stop()

	// Initial update
	d.updateState()

	// Keep polling
	for range ticker.C {
		d.updateState()
	}

	return nil
}

// updateState polls backend and updates all protocols
func (d *DaemonMode) updateState() {
	// Get now playing info
	track, err := d.backend.GetNowPlaying()
	if err != nil {
		return
	}

	// Get play state
	state, err := d.backend.GetPlayState()
	if err != nil {
		return
	}

	// Detect and update service
	if track != nil {
		newService := DetectService(track)
		if newService.Name() != d.service.Name() {
			d.service = newService
		}
	}

	// Update all protocols
	d.protocols.UpdateState(track, state)
}

// Shutdown cleanly shuts down the daemon
func (d *DaemonMode) Shutdown() error {
	return d.protocols.ShutdownAll()
}
