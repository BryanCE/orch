package settings

import (
	"fmt"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
)

// JsonSchemaNode is one node of the settings JSON Schema tree.
type JsonSchemaNode struct {
	Type             *string         `json:"type,omitempty"`
	Enum             []*schema.Value `json:"enum,omitempty"`
	Constant         *schema.Value   `json:"constant,omitempty"`
	Properties       *schema.Value   `json:"properties,omitempty"`
	Items            *schema.Value   `json:"items,omitempty"`
	Minimum          *float64        `json:"minimum,omitempty"`
	ExclusiveMinimum *float64        `json:"exclusiveMinimum,omitempty"`
	Maximum          *float64        `json:"maximum,omitempty"`
	Nullable         bool            `json:"nullable"`
}

var settingsSchemaOnce sync.Once

// SETTINGS_JSON_SCHEMA is the settings file schema as JSON Schema.
var SETTINGS_JSON_SCHEMA *schema.Value
var defs *schema.Value

func initializeSettingsSchema() {
	settingsSchemaOnce.Do(func() {
		document, err := schema.Decode(fileschema.SchemaJSON)
		if err != nil {
			panic(fmt.Sprintf("settings schema tree: cannot decode embedded settings schema: %v", err))
		}
		SETTINGS_JSON_SCHEMA = document.Get("install")
		if SETTINGS_JSON_SCHEMA == nil {
			panic("settings schema tree: embedded settings schema has no install schema")
		}
		defs = SETTINGS_JSON_SCHEMA.Get("$defs")
	})
}

func dereferenced(value *schema.Value) *schema.Value {
	if value == nil || value.Kind != schema.Object {
		return value
	}
	ref := value.Get("$ref")
	if ref == nil || ref.Kind != schema.String {
		return value
	}
	if defs == nil {
		return nil
	}
	return defs.Get(strings.TrimPrefix(ref.Str, "#/$defs/"))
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

// JsonSchemaNode returns the schema node represented by candidate, or nil when candidate is not an object.
func jsonSchemaNode(candidate *schema.Value) *JsonSchemaNode {
	initializeSettingsSchema()
	named := dereferenced(candidate)
	if named == nil || named.Kind != schema.Object {
		return nil
	}
	node, nullable := nullableBranch(named)
	value := dereferenced(node)
	if value == nil || value.Kind != schema.Object {
		return nil
	}
	result := &JsonSchemaNode{Nullable: nullable}
	if field := value.Get("type"); field != nil && field.Kind == schema.String {
		result.Type = &field.Str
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

func numberField(value *schema.Value, key string) *float64 {
	field := value.Get(key)
	if field == nil || field.Kind != schema.Number {
		return nil
	}
	return &field.Num
}

func findSchemaNode(key string) *JsonSchemaNode {
	initializeSettingsSchema()
	var current *schema.Value = SETTINGS_JSON_SCHEMA
	for _, segment := range strings.Split(key, ".") {
		properties := jsonSchemaNode(current)
		if properties == nil || properties.Properties == nil {
			return nil
		}
		current = properties.Properties.Get(segment)
	}
	return jsonSchemaNode(current)
}

// SchemaNode returns the node at a dotted key a caller has already established exists.
func SchemaNode(key string) (*JsonSchemaNode, error) {
	node := findSchemaNode(key)
	if node == nil {
		return nil, fmt.Errorf("settings schema has no value for %s", key)
	}
	return node, nil
}

// SchemaKeyPaths returns every dotted path the schema declares, parents included.
func SchemaKeyPaths() []string {
	initializeSettingsSchema()
	paths := make([]string, 0)
	var walk func(node *JsonSchemaNode, prefix string)
	walk = func(node *JsonSchemaNode, prefix string) {
		if node == nil || node.Properties == nil {
			return
		}
		for _, key := range node.Properties.Keys {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			paths = append(paths, path)
			walk(jsonSchemaNode(node.Properties.Get(key)), path)
		}
	}
	walk(jsonSchemaNode(SETTINGS_JSON_SCHEMA), "")
	return paths
}

func init() { initializeSettingsSchema() }

// PinnedSchemaValue returns the one value a path accepts, when it accepts exactly one.
func PinnedSchemaValue(key string) *schema.Value {
	node := findSchemaNode(key)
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
