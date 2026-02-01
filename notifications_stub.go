//go:build !linux

package main

import (
	"fmt"

	"github.com/stashluk/heostui/backend"
)

// NotificationService stub for non-Linux platforms
type NotificationService struct{}

// NewNotificationService returns an error on non-Linux platforms
func NewNotificationService() (*NotificationService, error) {
	return nil, fmt.Errorf("D-Bus notifications are only available on Linux")
}

// Protocol interface implementation (stubs)

// Name returns the protocol name
func (n *NotificationService) Name() string {
	return "D-Bus Notifications"
}

// Start is a no-op on non-Linux platforms
func (n *NotificationService) Start() error {
	return nil
}

// Shutdown is a no-op on non-Linux platforms
func (n *NotificationService) Shutdown() error {
	return nil
}

// UpdateState is a no-op on non-Linux platforms
func (n *NotificationService) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	return nil
}

// Enable is a no-op on non-Linux platforms
func (n *NotificationService) Enable() {}

// Disable is a no-op on non-Linux platforms
func (n *NotificationService) Disable() {}
