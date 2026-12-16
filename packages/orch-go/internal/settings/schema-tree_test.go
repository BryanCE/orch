package settings_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestSchemaTreeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/schema-tree.ts") {
		switch call.Fn {
		case "SETTINGS_JSON_SCHEMA":
			parity.Same(t, call, settings.TestRegistry(t).SettingsSchema())
		case "SchemaNode":
			key := parity.Arg[string](t, call, 0)
			node, err := settings.TestRegistry(t).SchemaNode(key)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, node)
			}
		case "SchemaKeyPaths":
			parity.Same(t, call, settings.TestRegistry(t).SchemaKeyPaths())
		case "PinnedSchemaValue":
			parity.Same(t, call, settings.TestRegistry(t).PinnedSchemaValue(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestJsonSchemaNodeDereferenceAndNullable(t *testing.T) {
	for _, raw := range []string{
		`{"type":"string"}`,
		`{"anyOf":[{"type":"string"},{"type":"null"}]}`,
		`{"$ref":"#/$defs/AdapterId"}`,
		`null`,
		`[]`,
	} {
		value, err := schema.Decode([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		_ = settings.TestRegistry(t).JSONSchemaNode(value)
	}
	if node := settings.TestRegistry(t).JSONSchemaNode(nil); node != nil {
		t.Fatalf("non-object candidate gave node %#v", node)
	}
}

func TestPinnedSchemaValueCanBeAbsent(t *testing.T) {
	if value := settings.TestRegistry(t).PinnedSchemaValue("runtime"); value != nil {
		t.Fatalf("runtime pinned value = %s, want no pinned value", schema.Encode(value))
	}
}
