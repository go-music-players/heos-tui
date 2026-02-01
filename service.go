package main

// Service represents a music service running on HEOS
type Service interface {
	// Name returns the display name of the service
	Name() string

	// SupportsFeature returns whether the service supports a specific feature
	SupportsFeature(feature ServiceFeature) bool

	// ThumbsUp gives a thumbs up to the current track (if supported)
	ThumbsUp(heos *HeosClient) error

	// ThumbsDown gives a thumbs down to the current track (if supported)
	ThumbsDown(heos *HeosClient) error
}

// ServiceFeature represents a feature that may or may not be supported by a service
type ServiceFeature int

const (
	FeatureThumbsUp ServiceFeature = iota
	FeatureThumbsDown
	FeaturePrevious
	FeatureSeek
	FeatureRepeat
	FeatureShuffle
)

// GenericService is a basic service implementation with no special features
type GenericService struct {
	name string
}

// NewGenericService creates a new generic service
func NewGenericService(name string) *GenericService {
	return &GenericService{name: name}
}

// Name returns the service name
func (s *GenericService) Name() string {
	if s.name == "" {
		return "Unknown Service"
	}
	return s.name
}

// SupportsFeature returns false for all features (generic service)
func (s *GenericService) SupportsFeature(feature ServiceFeature) bool {
	return false
}

// ThumbsUp is not supported for generic services
func (s *GenericService) ThumbsUp(heos *HeosClient) error {
	return nil // No-op
}

// ThumbsDown is not supported for generic services
func (s *GenericService) ThumbsDown(heos *HeosClient) error {
	return nil // No-op
}

// DetectService attempts to detect the current service based on now playing info
func DetectService(media *NowPlayingMedia) Service {
	if media == nil {
		return NewGenericService("Unknown")
	}

	// Check the service ID (sid) from the media info
	// sid = 1 is Pandora
	// We'll expand this as we test other services

	// For now, we'll use a heuristic: if the type is "station", it's likely Pandora
	if media.Type == "station" {
		return NewPandoraService()
	}

	return NewGenericService(media.Type)
}
