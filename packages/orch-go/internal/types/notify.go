package types

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// NotifierMetadata is host-integration metadata kept separate from delivery behavior.
type NotifierMetadata struct {
	RequiredConfig []orchd.NotifierField  `json:"requiredConfig"`
	Description    orchd.Optional[string] `json:"description,omitzero"`
}

// SinkConfig is what a notify entry configures for its sink.
type SinkConfig struct {
	URL     orchd.Optional[string]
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
