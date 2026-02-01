//go:build !linux

package main

import (
	"fmt"

	"github.com/stashluk/heostui/backend"
)

// MPRISProtocol stub for non-Linux platforms
type MPRISProtocol struct{}

// NewMPRISProtocol returns an error on non-Linux platforms
func NewMPRISProtocol(b backend.MusicBackend) (*MPRISProtocol, error) {
	return nil, fmt.Errorf("MPRIS is only available on Linux")
}

// Name returns the protocol name
func (m *MPRISProtocol) Name() string {
	return "MPRIS"
}

// Start is a no-op on non-Linux platforms
func (m *MPRISProtocol) Start() error {
	return nil
}

// Shutdown is a no-op on non-Linux platforms
func (m *MPRISProtocol) Shutdown() error {
	return nil
}

// UpdateState is a no-op on non-Linux platforms
func (m *MPRISProtocol) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	return nil
}
