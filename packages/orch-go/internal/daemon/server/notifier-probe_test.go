package server

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type probeNotifier struct {
	id        string
	available bool
	failure   error
	fields    []orchd.NotifierField
}

func (notifier probeNotifier) Id() string           { return notifier.id }
func (notifier probeNotifier) Label() string        { return notifier.id + " label" }
func (notifier probeNotifier) Remediation() *string { return nil }
func (notifier probeNotifier) Metadata() types.NotifierMetadata {
	return types.NotifierMetadata{RequiredConfig: notifier.fields}
}
func (notifier probeNotifier) Available(*types.GlobalSettings) (bool, error) {
	return notifier.available, notifier.failure
}
func (notifier probeNotifier) Dormant(*types.GlobalSettings) *string { return nil }
func (notifier probeNotifier) Deliver(context.Context, types.NotifyEvent, types.SinkConfig, types.GlobalSettings) (bool, error) {
	return false, nil
}

func TestProbeNotifiers(t *testing.T) {
	description := "A URL"
	secret := true
	choices, err := ProbeNotifiers(context.Background(), nil, []types.Notifier{
		probeNotifier{id: "ready", available: true, fields: []orchd.NotifierField{{Name: "url", Label: "Webhook URL", Description: &description, Secret: &secret}}},
		probeNotifier{id: "failed", available: true, failure: errors.New("probe failed")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 2 {
		t.Fatalf("got %d choices, want 2", len(choices))
	}
	if choices[0].Id != "ready" || choices[0].Label != "ready label" || !choices[0].Available || choices[0].Remediation != "fix: verify the adapter installation and configuration" {
		t.Fatalf("unexpected first choice: %+v", choices[0])
	}
	if choices[0].RequiredFields == nil || len(choices[0].RequiredFields) != 1 {
		t.Fatalf("first choice did not carry its required field: %+v", choices[0].RequiredFields)
	}
	field := (choices[0].RequiredFields)[0]
	if field.Name != "url" || field.Label != "Webhook URL" || field.Description == nil || *field.Description != description || field.Secret == nil || !*field.Secret {
		t.Fatalf("unexpected required field: %+v", field)
	}
	if choices[1].Available {
		t.Fatalf("failed probe reported available: %+v", choices[1])
	}
	if choices[1].RequiredFields == nil || len(choices[1].RequiredFields) != 0 {
		t.Fatalf("empty required fields must be an empty array: %+v", choices[1].RequiredFields)
	}
	if choices[1].Remediation == "" {
		t.Fatalf("missing remediation: %+v", choices[1])
	}
}
