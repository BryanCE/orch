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

// Notifier is the canonical host-integration contract.
type Notifier interface {
	Id() string
	Label() string
	Remediation() *string
	Metadata() NotifierMetadata
	Available(settings *InstallSettings) (bool, error)
	Dormant(settings *InstallSettings) *string
	Deliver(ctx context.Context, event NotifyEvent, config map[string]any, settings InstallSettings) (bool, error)
}

// NotifyEvent is the notification event declared by the protocol.
type NotifyEvent = orchd.NotifyEvent

// NotificationIo is the transport a delivery needs, injected for testable retries.
type NotificationIo struct {
	Send func(args []string) string `json:"-"`
	Wait func(ms int64)             `json:"-"`
}
