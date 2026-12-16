package settings_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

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
