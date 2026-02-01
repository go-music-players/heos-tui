//go:build !linux

package main

import (
	"fmt"

	"github.com/stashluk/heostui/backend"
)

// MPRISServer stub for non-Linux platforms
type MPRISServer struct{}

// NewMPRISServer returns an error on non-Linux platforms
func NewMPRISServer(b backend.MusicBackend) (*MPRISServer, error) {
	return nil, fmt.Errorf("MPRIS is only available on Linux (requires D-Bus)")
}

// Protocol interface implementation (stubs)

// Name returns the protocol name
func (m *MPRISServer) Name() string {
	return "MPRIS"
}

// Start is a no-op on non-Linux platforms
func (m *MPRISServer) Start() error {
	return nil
}

// Shutdown is a no-op on non-Linux platforms
func (m *MPRISServer) Shutdown() error {
	return nil
}

// UpdateState is a no-op on non-Linux platforms
func (m *MPRISServer) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	return nil
}
