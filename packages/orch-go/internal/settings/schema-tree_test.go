package settings

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func TestSchemaTreeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/schema-tree.ts") {
		switch call.Fn {
		case "SETTINGS_JSON_SCHEMA":
			parity.Same(t, call, SETTINGS_JSON_SCHEMA)
		case "SchemaNode":
			key := parity.Arg[string](t, call, 0)
			node, err := SchemaNode(key)
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, node)
			}
		case "SchemaKeyPaths":
			parity.Same(t, call, SchemaKeyPaths())
		case "PinnedSchemaValue":
			parity.Same(t, call, PinnedSchemaValue(parity.Arg[string](t, call, 0)))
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
		_ = jsonSchemaNode(value)
	}
	if node := jsonSchemaNode(nil); node != nil {
		t.Fatalf("non-object candidate gave node %#v", node)
	}
}

func TestPinnedSchemaValueCanBeAbsent(t *testing.T) {
	if value := PinnedSchemaValue("runtime"); value != nil {
		t.Fatalf("runtime pinned value = %s, want no pinned value", schema.Encode(value))
	}
}
