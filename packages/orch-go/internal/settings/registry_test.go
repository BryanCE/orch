package settings

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRegistryIsDisplayOrdered(t *testing.T) {
	if len(testRegistry(t).Specs()) == 0 {
		t.Fatal("registry is empty")
	}
	first := testRegistry(t).Specs()[0]
	if first.Key != "runtime" || first.Group != "runtime" {
		t.Fatalf("first setting = %q in group %q, want runtime", first.Key, first.Group)
	}
}

func TestRegistryDeclaresNamedKinds(t *testing.T) {
	cases := map[string]types.SettingKindName{
		"defaults.models":           types.SettingKindModels,
		"workers.compact_at_tokens": types.SettingKindCompaction,
		"council.models":            types.SettingKindLineup,
		APPEND_SYSTEM_KEY:           types.SettingKindPrompt,
		"notify":                    types.SettingKindSinks,
	}
	for key, want := range cases {
		spec, err := testRegistry(t).registeredSetting(key)
		if err != nil {
			t.Fatal(err)
		}
		if spec.Type.Kind != want {
			t.Fatalf("%s kind = %s, want %s", key, spec.Type.Kind, want)
		}
	}
}

func TestRuntimeIsReadOnly(t *testing.T) {
	spec, err := testRegistry(t).registeredSetting("runtime")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Write != nil || spec.Clear != nil {
		t.Fatal("runtime must declare no write and no clear")
	}
	if err := testRegistry(t).WriteRegisteredSetting(nil, "runtime", types.TextValue("node")); err == nil || err.Error() != "runtime is read-only" {
		t.Fatalf("write error = %v, want runtime is read-only", err)
	}
}

func TestUnknownSettingIsRefused(t *testing.T) {
	_, err := testRegistry(t).registeredSetting("nope")
	if err == nil || err.Error() != `unknown setting "nope"` {
		t.Fatalf("error = %v, want unknown setting", err)
	}
}

func TestNotifyEntryNamesItsSinkAndField(t *testing.T) {
	if _, err := testRegistry(t).notifyEntry(treeOf(t, `{"id":"webhook"}`)); err == nil || err.Error() != "the webhook sink needs a url" {
		t.Fatalf("webhook without url: error = %v", err)
	}
	if _, err := testRegistry(t).notifyEntry(treeOf(t, `{"id":"bogus"}`)); err == nil || !strings.HasPrefix(err.Error(), `unknown notify sink "bogus"`) {
		t.Fatalf("unknown sink: error = %v", err)
	}
}

func TestNumberKindTakesExclusiveMinimumAsWholeFloor(t *testing.T) {
	zero := 0.0
	integer := "integer"
	kind := numberKind(jsonSchemaNode{Type: orchd.Some(integer), ExclusiveMinimum: orchd.Some(zero)})
	if !kind.Min.Set || kind.Min.Value != 1 {
		t.Fatalf("min = %v, want 1", kind.Min)
	}
	if !kind.Whole.Set || !kind.Whole.Value {
		t.Fatal("integer must be whole")
	}
}

func TestAllowListRefusesReadOnlySettings(t *testing.T) {
	if err := testRegistry(t).writeAgentWritableSettings(context.Background(), nil, treeOf(t, `["runtime"]`)); err == nil {
		t.Fatal("allowing a read-only setting must fail")
	}
}

func TestRegistryParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/registry.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "settingsHelp":
				helps := make([][2]string, len(testRegistry(t).Specs()))
				for i, spec := range testRegistry(t).Specs() {
					helps[i] = [2]string{spec.Key, spec.Help}
				}
				parity.Same(t, call, helps)
			case "registeredSetting":
				key := parity.Arg[string](t, call, 0)
				spec, err := testRegistry(t).registeredSetting(key)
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

// testRegistry is the registry a test declares settings through.
func testRegistry(t testing.TB) *Registry {
	t.Helper()
	reg, err := LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func treeOf(t *testing.T, text string) *schema.Value {
	t.Helper()
	root, err := schema.Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return root
}
