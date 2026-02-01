//go:build !linux

package main

import (
	"github.com/stashluk/heostui/backend"
)

// MPRISAdapter stub for non-Linux platforms
type MPRISAdapter struct {
	backend backend.MusicBackend
}

// NewMPRISAdapter creates a new adapter (stub)
func NewMPRISAdapter(b backend.MusicBackend) *MPRISAdapter {
	return &MPRISAdapter{backend: b}
}
