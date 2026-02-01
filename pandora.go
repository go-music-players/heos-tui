package main

import (
	"fmt"

	"github.com/stashluk/heostui/backend"
	"github.com/stashluk/heostui/backend/heos"
)

// PandoraService implements Pandora-specific features
type PandoraService struct{}

// NewPandoraService creates a new Pandora service
func NewPandoraService() *PandoraService {
	return &PandoraService{}
}

// Name returns the service name
func (s *PandoraService) Name() string {
	return "Pandora"
}

// SupportsFeature returns whether Pandora supports a specific feature
func (s *PandoraService) SupportsFeature(feature ServiceFeature) bool {
	switch feature {
	case FeatureThumbsUp, FeatureThumbsDown:
		return true
	case FeaturePrevious:
		return false // Pandora doesn't support going back
	case FeatureSeek:
		return false // Pandora doesn't support seeking
	case FeatureRepeat, FeatureShuffle:
		return false // Not applicable to Pandora stations
	default:
		return false
	}
}

// ThumbsUp gives a thumbs up to the current song on Pandora
// This uses HEOS preset station command with preset ID 11
// Note: This only works with HEOS backends
func (s *PandoraService) ThumbsUp(b backend.MusicBackend) error {
	// Type assert to HEOS backend (Pandora thumbs up/down are HEOS-specific)
	heosBackend, ok := b.(*heos.Backend)
	if !ok {
		return fmt.Errorf("thumbs up is only supported with HEOS backend")
	}

	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=11", heosBackend.GetPlayerID())
	_, err := heosBackend.SendCommand(cmd)
	return err
}

// ThumbsDown gives a thumbs down to the current song on Pandora
// This uses HEOS preset station command with preset ID 12
// Note: This will skip the song and give it a thumbs down
// Note: This only works with HEOS backends
func (s *PandoraService) ThumbsDown(b backend.MusicBackend) error {
	// Type assert to HEOS backend (Pandora thumbs up/down are HEOS-specific)
	heosBackend, ok := b.(*heos.Backend)
	if !ok {
		return fmt.Errorf("thumbs down is only supported with HEOS backend")
	}

	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=12", heosBackend.GetPlayerID())
	_, err := heosBackend.SendCommand(cmd)
	return err
}
