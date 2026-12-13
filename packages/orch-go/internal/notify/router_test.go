package notify

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type routerTestNotifier struct {
	metadata types.NotifierMetadata
}

func (n routerTestNotifier) Id() string                                   { return "webhook" }
func (n routerTestNotifier) Label() string                                { return "Webhook" }
func (n routerTestNotifier) Remediation() *string                         { return nil }
func (n routerTestNotifier) Metadata() types.NotifierMetadata             { return n.metadata }
func (routerTestNotifier) Available(*types.InstallSettings) (bool, error) { return true, nil }
func (routerTestNotifier) Dormant(*types.InstallSettings) *string         { return nil }
func (routerTestNotifier) Deliver(context.Context, types.NotifyEvent, map[string]any, types.InstallSettings) (bool, error) {
	return true, nil
}

func TestNotifierRegistryValidate(t *testing.T) {
	registry := CreateNotifierRegistry("", types.InstallSettings{}, []types.Notifier{
		routerTestNotifier{metadata: types.NotifierMetadata{RequiredConfig: []types.NotifierConfigField{{Name: "url", Label: "Webhook URL"}}}},
	}, NotifierRegistryOptions{})
	if got := registry.Validate(types.NotifyEntry{ID: "unknown"}); len(got) != 1 || got[0] != "unknown notifier: unknown" {
		t.Fatalf("Validate unknown = %#v", got)
	}
	if got := registry.Validate(types.NotifyEntry{ID: "webhook"}); len(got) != 1 || got[0] != "webhook requires url" {
		t.Fatalf("Validate missing url = %#v", got)
	}
	url := "https://example.test"
	if got := registry.Validate(types.NotifyEntry{ID: "webhook", URL: &url}); len(got) != 0 {
		t.Fatalf("Validate configured webhook = %#v", got)
	}
}
