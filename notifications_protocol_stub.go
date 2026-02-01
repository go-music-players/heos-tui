//go:build !linux

package main

import (
	"fmt"

	"github.com/stashluk/heostui/backend"
)

// NotificationsProtocol stub for non-Linux platforms
type NotificationsProtocol struct{}

// NewNotificationsProtocol returns an error on non-Linux platforms
func NewNotificationsProtocol() (*NotificationsProtocol, error) {
	return nil, fmt.Errorf("D-Bus notifications are only available on Linux")
}

// Name returns the protocol name
func (n *NotificationsProtocol) Name() string {
	return "D-Bus Notifications"
}

// Start is a no-op on non-Linux platforms
func (n *NotificationsProtocol) Start() error {
	return nil
}

// Shutdown is a no-op on non-Linux platforms
func (n *NotificationsProtocol) Shutdown() error {
	return nil
}

// UpdateState is a no-op on non-Linux platforms
func (n *NotificationsProtocol) UpdateState(track *backend.TrackInfo, state backend.PlayState) error {
	return nil
}
