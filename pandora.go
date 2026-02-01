package main

import "fmt"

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
func (s *PandoraService) ThumbsUp(heos *HeosClient) error {
	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=11", heos.playerID)
	_, err := heos.sendCommand(cmd)
	return err
}

// ThumbsDown gives a thumbs down to the current song on Pandora
// This uses HEOS preset station command with preset ID 12
// Note: This will skip the song and give it a thumbs down
func (s *PandoraService) ThumbsDown(heos *HeosClient) error {
	cmd := fmt.Sprintf("heos://player/play_preset_station?pid=%s&preset=12", heos.playerID)
	_, err := heos.sendCommand(cmd)
	return err
}
