package server_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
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
	choices, err := server.ProbeNotifiers(context.Background(), func(string) string { return "" }, nil, []types.Notifier{
		probeNotifier{id: "ready", available: true, fields: []orchd.NotifierField{{Name: "url", Label: "Webhook URL", Description: description, Secret: orchd.Some(secret)}}},
		probeNotifier{id: "failed", available: true, failure: errors.New("probe failed")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 2 {
		t.Fatalf("got %d choices, want 2", len(choices))
	}
	checkReadyProbeChoice(t, choices[0], description)
	checkFailedProbeChoice(t, choices[1])
}

// checkReadyProbeChoice asserts the choice of a probe that passed: its identity, its one required field and its remediation.
func checkReadyProbeChoice(t *testing.T, choice orchd.NotifierChoice, description string) {
	t.Helper()
	if choice.Id != "ready" || choice.Label != "ready label" || !choice.Available || choice.Remediation != "fix: verify the adapter installation and configuration" {
		t.Fatalf("unexpected first choice: %+v", choice)
	}
	if choice.RequiredFields == nil || len(choice.RequiredFields) != 1 {
		t.Fatalf("first choice did not carry its required field: %+v", choice.RequiredFields)
	}
	field := (choice.RequiredFields)[0]
	if field.Name != "url" || field.Label != "Webhook URL" || field.Description != description || !field.Secret.Set || !field.Secret.Value {
		t.Fatalf("unexpected required field: %+v", field)
	}
}

// checkFailedProbeChoice asserts the choice of a probe that failed: unavailable, no required fields, and a remediation.
func checkFailedProbeChoice(t *testing.T, choice orchd.NotifierChoice) {
	t.Helper()
	if choice.Available {
		t.Fatalf("failed probe reported available: %+v", choice)
	}
	if choice.RequiredFields == nil || len(choice.RequiredFields) != 0 {
		t.Fatalf("empty required fields must be an empty array: %+v", choice.RequiredFields)
	}
	if choice.Remediation == "" {
		t.Fatalf("missing remediation: %+v", choice)
	}
}
