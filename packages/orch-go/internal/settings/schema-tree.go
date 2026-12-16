package settings

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// jsonSchemaNode is one node of the settings JSON Schema tree.
type jsonSchemaNode struct {
	Type             orchd.Optional[string]  `json:"type,omitzero"`
	Enum             []*schema.Value         `json:"enum,omitempty"`
	Constant         *schema.Value           `json:"constant,omitempty"`
	Properties       *schema.Value           `json:"properties,omitempty"`
	Items            *schema.Value           `json:"items,omitempty"`
	Minimum          orchd.Optional[float64] `json:"minimum,omitzero"`
	ExclusiveMinimum orchd.Optional[float64] `json:"exclusiveMinimum,omitzero"`
	Maximum          orchd.Optional[float64] `json:"maximum,omitzero"`
	Nullable         bool                    `json:"nullable"`
}

func (r *Registry) dereferenced(value *schema.Value) *schema.Value {
	if value == nil || value.Kind != schema.Object {
		return value
	}
	ref := value.Get("$ref")
	if ref == nil || ref.Kind != schema.String {
		return value
	}
	if r.defs == nil {
		return nil
	}
	return r.defs.Get(strings.TrimPrefix(ref.Str, "#/$defs/"))
}

func isNullNode(value *schema.Value) bool {
	return value != nil && value.Kind == schema.Object && value.Text("type") == "null"
}

func nullableBranch(value *schema.Value) (*schema.Value, bool) {
	branches := value.Get("anyOf")
	if branches == nil || branches.Kind != schema.Array || len(branches.Items) != 2 {
		return value, false
	}
	var node *schema.Value
	hasNull := false
	for _, branch := range branches.Items {
		if isNullNode(branch) {
			hasNull = true
		} else {
			node = branch
		}
	}
	if node == nil || !hasNull {
		return value, false
	}
	return node, true
}

// jsonSchemaNode returns the schema node represented by candidate, or nil when candidate is not an object.
func (r *Registry) jsonSchemaNode(candidate *schema.Value) *jsonSchemaNode {
	named := r.dereferenced(candidate)
	if named == nil || named.Kind != schema.Object {
		return nil
	}
	node, nullable := nullableBranch(named)
	value := r.dereferenced(node)
	if value == nil || value.Kind != schema.Object {
		return nil
	}
	result := &jsonSchemaNode{Nullable: nullable}
	if field := value.Get("type"); field != nil && field.Kind == schema.String {
		result.Type = orchd.Some(field.Str)
	}
	if field := value.Get("enum"); field != nil && field.Kind == schema.Array {
		result.Enum = field.Items
	}
	result.Constant = value.Get("const")
	if field := value.Get("properties"); field != nil && field.Kind == schema.Object {
		result.Properties = field
	}
	result.Items = value.Get("items")
	result.Minimum = numberField(value, "minimum")
	result.ExclusiveMinimum = numberField(value, "exclusiveMinimum")
	result.Maximum = numberField(value, "maximum")
	return result
}

func numberField(value *schema.Value, key string) orchd.Optional[float64] {
	field := value.Get(key)
	if field == nil || field.Kind != schema.Number {
		return orchd.Optional[float64]{}
	}
	return orchd.Some(field.Num)
}

func (r *Registry) findSchemaNode(key string) *jsonSchemaNode {
	var current *schema.Value = r.settingsSchema
	for _, segment := range strings.Split(key, ".") {
		properties := r.jsonSchemaNode(current)
		if properties == nil || properties.Properties == nil {
			return nil
		}
		current = properties.Properties.Get(segment)
	}
	return r.jsonSchemaNode(current)
}

// schemaNode returns the node at a dotted key a caller has already established exists.
func (r *Registry) schemaNode(key string) (*jsonSchemaNode, error) {
	node := r.findSchemaNode(key)
	if node == nil {
		return nil, fmt.Errorf("settings schema has no value for %s", key)
	}
	return node, nil
}

// schemaKeyPaths returns every dotted path the schema declares, parents included.
func (r *Registry) schemaKeyPaths() []string {
	paths := make([]string, 0)
	var walk func(node *jsonSchemaNode, prefix string)
	walk = func(node *jsonSchemaNode, prefix string) {
		if node == nil || node.Properties == nil {
			return
		}
		for _, key := range node.Properties.Keys {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			paths = append(paths, path)
			walk(r.jsonSchemaNode(node.Properties.Get(key)), path)
		}
	}
	walk(r.jsonSchemaNode(r.settingsSchema), "")
	return paths
}

// pinnedSchemaValue returns the one value a path accepts, when it accepts exactly one.
func (r *Registry) pinnedSchemaValue(key string) *schema.Value {
	node := r.findSchemaNode(key)
	if node == nil {
		return nil
	}
	if node.Constant != nil {
		return node.Constant
	}
	if len(node.Enum) == 1 {
		return node.Enum[0]
	}
	return nil
}
