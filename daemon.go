package main

import (
	"fmt"
	"time"
)

// DaemonMode runs heostui as a background daemon
type DaemonMode struct {
	heos      *HeosClient
	protocols *ProtocolManager
	service   Service
}

// NewDaemonMode creates a new daemon mode instance
func NewDaemonMode(heos *HeosClient, protocols *ProtocolManager) *DaemonMode {
	return &DaemonMode{
		heos:      heos,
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

// updateState polls HEOS and updates all protocols
func (d *DaemonMode) updateState() {
	// Get now playing info
	media, err := d.heos.GetNowPlaying()
	if err != nil {
		return
	}

	// Get play state
	state, err := d.heos.GetPlayState()
	if err != nil {
		return
	}

	// Detect and update service
	if media != nil {
		newService := DetectService(media)
		if newService.Name() != d.service.Name() {
			d.service = newService
		}
	}

	// Update all protocols
	d.protocols.UpdateState(media, state)
}

// Shutdown cleanly shuts down the daemon
func (d *DaemonMode) Shutdown() error {
	return d.protocols.ShutdownAll()
}
