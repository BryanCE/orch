package settings_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRegistryIsDisplayOrdered(t *testing.T) {
	if len(settings.TestRegistry(t).Specs()) == 0 {
		t.Fatal("registry is empty")
	}
	first := settings.TestRegistry(t).Specs()[0]
	if first.Key != "runtime" || first.Group != "runtime" {
		t.Fatalf("first setting = %q in group %q, want runtime", first.Key, first.Group)
	}
}

func TestRegistryDeclaresNamedKinds(t *testing.T) {
	cases := map[string]types.SettingKindName{
		"defaults.models":           types.SettingKindModels,
		"workers.compact_at_tokens": types.SettingKindCompaction,
		"council.models":            types.SettingKindLineup,
		settings.APPEND_SYSTEM_KEY:  types.SettingKindPrompt,
		"notify":                    types.SettingKindSinks,
	}
	for key, want := range cases {
		spec, err := settings.TestRegistry(t).RegisteredSetting(key)
		if err != nil {
			t.Fatal(err)
		}
		if spec.Type.Kind != want {
			t.Fatalf("%s kind = %s, want %s", key, spec.Type.Kind, want)
		}
	}
}

func TestRuntimeIsReadOnly(t *testing.T) {
	spec, err := settings.TestRegistry(t).RegisteredSetting("runtime")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Write != nil || spec.Clear != nil {
		t.Fatal("runtime must declare no write and no clear")
	}
	if err := settings.TestRegistry(t).WriteRegisteredSetting(nil, "runtime", types.TextValue("node")); err == nil || err.Error() != "runtime is read-only" {
		t.Fatalf("write error = %v, want runtime is read-only", err)
	}
}

func TestUnknownSettingIsRefused(t *testing.T) {
	_, err := settings.TestRegistry(t).RegisteredSetting("nope")
	if err == nil || err.Error() != `unknown setting "nope"` {
		t.Fatalf("error = %v, want unknown setting", err)
	}
}

func TestNotifyEntryNamesItsSinkAndField(t *testing.T) {
	if _, err := settings.TestRegistry(t).NotifyEntry(settings.TreeOf(t, `{"id":"webhook"}`)); err == nil || err.Error() != "the webhook sink needs a url" {
		t.Fatalf("webhook without url: error = %v", err)
	}
	if _, err := settings.TestRegistry(t).NotifyEntry(settings.TreeOf(t, `{"id":"bogus"}`)); err == nil || !strings.HasPrefix(err.Error(), `unknown notify sink "bogus"`) {
		t.Fatalf("unknown sink: error = %v", err)
	}
}

func TestNumberKindTakesExclusiveMinimumAsWholeFloor(t *testing.T) {
	zero := 0.0
	integer := "integer"
	kind := settings.NumberKind(settings.JSONSchemaNode{Type: orchd.Some(integer), ExclusiveMinimum: orchd.Some(zero)})
	if !kind.Min.Set || kind.Min.Value != 1 {
		t.Fatalf("min = %v, want 1", kind.Min)
	}
	if !kind.Whole.Set || !kind.Whole.Value {
		t.Fatal("integer must be whole")
	}
}

func TestAllowListRefusesReadOnlySettings(t *testing.T) {
	if err := settings.TestRegistry(t).WriteAgentWritableSettings(context.Background(), nil, settings.TreeOf(t, `["runtime"]`)); err == nil {
		t.Fatal("allowing a read-only setting must fail")
	}
}

func TestRegistryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/registry.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsHelp":
				helps := make([][2]string, len(settings.TestRegistry(t).Specs()))
				for i, spec := range settings.TestRegistry(t).Specs() {
					helps[i] = [2]string{spec.Key, spec.Help}
				}
				parity.Same(t, call, helps)
			case "registeredSetting":
				key := parity.Arg[string](t, call, 0)
				spec, err := settings.TestRegistry(t).RegisteredSetting(key)
				if err != nil {
					parity.Same(t, call, map[string]string{"error": err.Error()})
					return
				}
				parity.Same(t, call, spec)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
