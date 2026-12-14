package types

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// NotifierConfigField is a required configuration value collected for a notifier.
type NotifierConfigField struct {
	Name        string  `json:"name"`
	Label       string  `json:"label"`
	Description *string `json:"description,omitempty"`
	Secret      *bool   `json:"secret,omitempty"`
}

// NotifierMetadata is host-integration metadata kept separate from delivery behavior.
type NotifierMetadata struct {
	RequiredConfig []NotifierConfigField `json:"requiredConfig"`
	Description    *string               `json:"description,omitempty"`
}

// SinkConfig is what a notify entry configures for its sink.
type SinkConfig struct {
	URL     *string
	Command []string
}

// Notifier is the canonical host-integration contract.
type Notifier interface {
	Id() string
	Label() string
	Remediation() *string
	Metadata() NotifierMetadata
	Available(settings *GlobalSettings) (bool, error)
	Dormant(settings *GlobalSettings) *string
	Deliver(ctx context.Context, event NotifyEvent, config SinkConfig, settings GlobalSettings) (bool, error)
}

// NotifyEvent is the notification event declared by the protocol.
type NotifyEvent = orchd.NotifyEvent

// NotificationIo is the transport a delivery needs, injected for testable retries.
type NotificationIo struct {
	// Send runs herdr with args and returns its answer. An error means herdr could not be run.
	Send func(args []string) (string, error) `json:"-"`
	// Wait stands in for the retry module's sleep between two tries, so a test does not wait on the real clock.
	// Nil sleeps.
	Wait func(ms int64) `json:"-"`
}
