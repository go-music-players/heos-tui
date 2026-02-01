package main

import (
	"fmt"
	"sync"

	"github.com/stashluk/heostui/backend"
)

// Protocol represents a control interface that can be enabled/disabled
type Protocol interface {
	// Name returns the protocol name (e.g., "MPRIS", "HTTP API", "MQTT")
	Name() string

	// Start initializes and starts the protocol
	Start() error

	// Shutdown cleanly shuts down the protocol
	Shutdown() error

	// UpdateState notifies the protocol of playback state changes
	UpdateState(track *backend.TrackInfo, state backend.PlayState) error
}

// ProtocolManager manages multiple control protocols
type ProtocolManager struct {
	protocols []Protocol
	mu        sync.RWMutex
}

// NewProtocolManager creates a new protocol manager
func NewProtocolManager() *ProtocolManager {
	return &ProtocolManager{
		protocols: make([]Protocol, 0),
	}
}

// Register adds a protocol to the manager
func (pm *ProtocolManager) Register(p Protocol) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.protocols = append(pm.protocols, p)
	return nil
}

// StartAll starts all registered protocols
func (pm *ProtocolManager) StartAll() error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var errors []error
	for _, p := range pm.protocols {
		if err := p.Start(); err != nil {
			errors = append(errors, fmt.Errorf("%s: %w", p.Name(), err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to start protocols: %v", errors)
	}

	return nil
}

// ShutdownAll shuts down all registered protocols
func (pm *ProtocolManager) ShutdownAll() error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	for _, p := range pm.protocols {
		p.Shutdown() // Ignore errors during shutdown
	}

	return nil
}

// UpdateState updates all protocols with current playback state
func (pm *ProtocolManager) UpdateState(track *backend.TrackInfo, state backend.PlayState) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	for _, p := range pm.protocols {
		p.UpdateState(track, state) // Ignore errors for now
	}
}

// Count returns the number of registered protocols
func (pm *ProtocolManager) Count() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.protocols)
}

// List returns names of all registered protocols
func (pm *ProtocolManager) List() []string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	names := make([]string, len(pm.protocols))
	for i, p := range pm.protocols {
		names[i] = p.Name()
	}
	return names
}
