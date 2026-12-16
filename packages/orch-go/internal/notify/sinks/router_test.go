package sinks_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type routerTestNotifier struct {
	metadata types.NotifierMetadata
}

func (n routerTestNotifier) Id() string                                  { return "webhook" }
func (n routerTestNotifier) Label() string                               { return "Webhook" }
func (n routerTestNotifier) Remediation() *string                        { return nil }
func (n routerTestNotifier) Metadata() types.NotifierMetadata            { return n.metadata }
func (routerTestNotifier) Available(*types.GlobalSettings) (bool, error) { return true, nil }
func (routerTestNotifier) Dormant(*types.GlobalSettings) *string         { return nil }
func (routerTestNotifier) Deliver(context.Context, types.NotifyEvent, types.SinkConfig, types.GlobalSettings) (bool, error) {
	return true, nil
}

func TestNotifierRegistryValidate(t *testing.T) {
	registry := sinks.CreateNotifierRegistry("", types.GlobalSettings{}, []types.Notifier{
		routerTestNotifier{metadata: types.NotifierMetadata{RequiredConfig: []orchd.NotifierField{{Name: "url", Label: "Webhook URL"}}}},
	}, sinks.NotifierRegistryOptions{})
	if got := registry.Validate(types.NotifyEntry{ID: "unknown"}); len(got) != 1 || got[0] != "unknown notifier: unknown" {
		t.Fatalf("Validate unknown = %#v", got)
	}
	if got := registry.Validate(types.NotifyEntry{ID: "webhook"}); len(got) != 1 || got[0] != "webhook requires url" {
		t.Fatalf("Validate missing url = %#v", got)
	}
	url := "https://example.test"
	if got := registry.Validate(types.NotifyEntry{ID: "webhook", URL: orchd.Some(url)}); len(got) != 0 {
		t.Fatalf("Validate configured webhook = %#v", got)
	}
}
