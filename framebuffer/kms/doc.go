/*
Package kms opens DRM/KMS displays with dumb scanout buffers on Linux and
FreeBSD amd64, selecting a connected output and display mode. Refresh uses
triple-buffered scanout and vblank-synchronized page flips. Opening a display
requires permission to acquire DRM master, which an active compositor usually
holds.
*/
package kms

import (
	"errors"
	"time"
)

var (
	// ErrNoConnector indicates that no connected output matches the configuration.
	ErrNoConnector = errors.New("kms: no suitable connected connector")
	// ErrNotSupported indicates that an operation or platform is unsupported.
	ErrNotSupported = errors.New("kms: operation not supported")
)

// Config selects a DRM card, connected connector, and display mode. Device
// defaults to /dev/dri/card0. Connector accepts names such as HDMI-A-1. When
// Width and Height are nonzero, the matching mode is selected exactly; when
// both are zero, the connector's preferred mode is used.
type Config struct {
	// Device is the DRM card path; it defaults to /dev/dri/card0.
	Device string
	// Connector selects an output by name, such as HDMI-A-1.
	Connector string
	// Width and Height select an exact display mode when both are positive.
	Width, Height int
}

// FrameTiming records CPU-side presentation time for one frame.
type FrameTiming struct {
	// Scanout is the time spent preparing the free scanout buffer, including
	// conversion, copying and software rotation as applicable.
	Scanout time.Duration
	// PageFlip is the time spent waiting for the prior flip and queuing this one.
	PageFlip time.Duration
}
