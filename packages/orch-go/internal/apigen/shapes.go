package apigen

import (
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// shapeRules is what differs between the Go types of two sets of JSON Schemas.
type shapeRules struct {
	// comment follows a struct's name in its doc comment.
	comment string
	// optional says whether the key of an object may be left out.
	optional func(object *schema.Value, key string) bool
	// absent is the Go type of the key of struct structName that may be left out, given the type of its
	// value, and the json tag option that leaves it out. Nil holds the value by a pointer.
	absent func(structName, key, goType string) (string, string)
	// nullable is the Go type of a value of type inner that may be null.
	nullable func(inner string) string
	// patch is the Go type of an optional key whose value may be null, given the type of the non-null
	// value. It tells a key left out from a key set to null. Nil keeps the nullable type for such a key.
	patch func(inner string) string
	// reference is the Go type of a `$ref` to the schema called name.
	reference func(shapes *shapes, name string, node *schema.Value) string
}

// shapes turns JSON Schema nodes into Go types and collects the structs they need, in the order
// they are first met. How a node becomes a type:
//
//   - An object with properties is a struct, named by the caller for the path that leads to it.
//   - An object without properties is a map from a string to the type of its values.
//   - An array is a slice of the type of its items. A tuple whose places share a type is a slice
//     of that type.
//   - A string, a list of strings to choose from and a constant string are a string. A number is a
//     float64, an integer an int64 and a boolean a bool, as in package orchd.
//   - A `$ref` and a value that may be null are what the rules say.
//   - A choice between other shapes is the value's own JSON.
type shapes struct {
	rules        shapeRules
	declarations []string
	declared     map[string]bool
	// named is the Go type already made for a `$ref`, by the reference's text.
	named map[string]string
	// resolving holds each `$ref` whose type is being worked out, to catch one that holds itself.
	resolving map[string]bool
	err       error
}

func newShapes(rules shapeRules) *shapes {
	return &shapes{rules: rules, declared: map[string]bool{}, named: map[string]string{}, resolving: map[string]bool{}}
}

func (t *shapes) fail(message string) {
	if t.err == nil {
		t.err = errors.New(message)
	}
}

// referenceName is the name of the schema a node's `$ref` points at, in a document's `$defs` or in
// its `components.schemas`.
func referenceName(node *schema.Value) (string, bool) {
	reference := node.Text("$ref")
	for _, prefix := range []string{"#/$defs/", "#/components/schemas/"} {
		if strings.HasPrefix(reference, prefix) {
			return strings.TrimPrefix(reference, prefix), true
		}
	}
	return "", false
}

// structOf declares node as a struct called name and returns that name. A node that is not an
// object with properties returns "".
func (t *shapes) structOf(name string, node *schema.Value) string {
	properties := node.Get("properties")
	if properties == nil || len(properties.Keys) == 0 {
		return ""
	}
	if t.declared[name] {
		t.fail(fmt.Sprintf("two shapes are both named %s", name))
		return name
	}
	t.declared[name] = true
	// The slot is taken before the fields are walked, so a struct comes before the structs it holds.
	slot := len(t.declarations)
	t.declarations = append(t.declarations, "")
	var out strings.Builder
	fmt.Fprintf(&out, "// %s %s\n", name, t.rules.comment)
	if description := node.Text("description"); description != "" {
		fmt.Fprintf(&out, "// %s\n", oneLine(description))
	}
	fmt.Fprintf(&out, "type %s struct {\n", name)
	for _, key := range properties.Keys {
		property := properties.Fields[key]
		if description := property.Text("description"); description != "" {
			fmt.Fprintf(&out, "\t// %s\n", oneLine(description))
		}
		if inner, nullable := nullableOf(property); nullable && t.rules.patch != nil && t.rules.optional(node, key) {
			fmt.Fprintf(&out, "\t%s %s `json:\"%s,omitzero\"`\n", pascal(key), t.rules.patch(t.typeOf(name+pascal(key), inner)), key)
			continue
		}
		goType := t.typeOf(name+pascal(key), property)
		if t.rules.optional(node, key) {
			fieldType, omit := absentAsNil(goType), "omitempty"
			if t.rules.absent != nil {
				fieldType, omit = t.rules.absent(name, key, goType)
			}
			fmt.Fprintf(&out, "\t%s %s `json:\"%s,%s\"`\n", pascal(key), fieldType, key, omit)
		} else {
			fmt.Fprintf(&out, "\t%s %s `json:\"%s\"`\n", pascal(key), goType, key)
		}
	}
	out.WriteString("}\n")
	t.declarations[slot] = out.String()
	return name
}

// required says whether an object's `required` list holds key.
func required(object *schema.Value, key string) bool {
	list := object.Get("required")
	if list == nil {
		return false
	}
	for _, each := range list.Items {
		if each.Kind == schema.String && each.Str == key {
			return true
		}
	}
	return false
}

// oneLine is a description on one comment line.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// absentAsNil is the type of a field that may be left out: a slice, a map, raw JSON and a pointer
// are nil when absent, and anything else is held by a pointer.
func absentAsNil(goType string) string {
	if strings.HasPrefix(goType, "[]") || strings.HasPrefix(goType, "map[") || strings.HasPrefix(goType, "*") || goType == "json.RawMessage" {
		return goType
	}
	return "*" + goType
}

// typeOf is the Go type of a schema node. name is the name its struct takes when it is an object
// with properties that no `$ref` names.
func (t *shapes) typeOf(name string, node *schema.Value) string {
	if definition, ok := referenceName(node); ok {
		reference := node.Text("$ref")
		if made, ok := t.named[reference]; ok {
			return made
		}
		if t.resolving[reference] {
			t.fail(fmt.Sprintf("%s refers to itself", reference))
			return "json.RawMessage"
		}
		t.resolving[reference] = true
		made := t.rules.reference(t, definition, node)
		delete(t.resolving, reference)
		t.named[reference] = made
		return made
	}
	if inner, nullable := nullableOf(node); nullable {
		return t.rules.nullable(t.typeOf(name, inner))
	}
	if node.Get("anyOf") != nil || node.Get("oneOf") != nil || node.Get("allOf") != nil {
		return "json.RawMessage"
	}
	if node.Get("enum") != nil || node.Get("const") != nil {
		return scalarOf(node)
	}
	switch node.Text("type") {
	case "string":
		return "string"
	case "number":
		return "float64"
	case "integer":
		return "int64"
	case "boolean":
		return "bool"
	case "array":
		return "[]" + t.itemOf(name+"Item", node)
	case "object":
		if made := t.structOf(name, node); made != "" {
			return made
		}
		values := node.Get("additionalProperties")
		if values == nil || values.Kind != schema.Object {
			return "map[string]json.RawMessage"
		}
		return "map[string]" + t.typeOf(name+"Value", values)
	}
	return "json.RawMessage"
}

// itemOf is the Go type of an array's items: the type of `items`, or of a tuple's places when they
// all share one, or the item's own JSON.
func (t *shapes) itemOf(name string, node *schema.Value) string {
	places := node.Get("prefixItems")
	if places == nil {
		if items := node.Get("items"); items != nil && items.Kind == schema.Object {
			return t.typeOf(name, items)
		}
		return "json.RawMessage"
	}
	shared := ""
	for _, place := range places.Items {
		each := t.typeOf(name, place)
		if shared != "" && shared != each {
			return "json.RawMessage"
		}
		shared = each
	}
	if rest := node.Get("items"); rest != nil && rest.Kind == schema.Object && t.typeOf(name, rest) != shared {
		return "json.RawMessage"
	}
	if shared == "" {
		return "json.RawMessage"
	}
	return shared
}

// scalarOf is the Go type of an `enum` or a `const`: the type its values share, or raw JSON.
func scalarOf(node *schema.Value) string {
	values := []*schema.Value{}
	if constant := node.Get("const"); constant != nil {
		values = append(values, constant)
	}
	if choices := node.Get("enum"); choices != nil {
		values = append(values, choices.Items...)
	}
	kind := ""
	for _, value := range values {
		var each string
		switch value.Kind {
		case schema.String:
			each = "string"
		case schema.Number:
			each = "float64"
		case schema.Bool:
			each = "bool"
		case schema.Null, schema.Array, schema.Object:
			each = "json.RawMessage"
		}
		if kind != "" && kind != each {
			return "json.RawMessage"
		}
		kind = each
	}
	if kind == "" {
		return "json.RawMessage"
	}
	return kind
}

// nullableOf is the schema a nullable node wraps: one schema beside `{"type":"null"}` in an
// `anyOf`, or one type beside "null" in a `type` list.
func nullableOf(node *schema.Value) (*schema.Value, bool) {
	if options := node.Get("anyOf"); options != nil && len(options.Items) == 2 {
		for index, option := range options.Items {
			if option.Text("type") == "null" {
				return options.Items[1-index], true
			}
		}
	}
	if list := node.Get("type"); list != nil && list.Kind == schema.Array && len(list.Items) == 2 {
		for index, each := range list.Items {
			if each.Kind == schema.String && each.Str == "null" {
				other := list.Items[1-index]
				return &schema.Value{Kind: schema.Object, Keys: []string{"type"}, Fields: map[string]*schema.Value{"type": other}}, true
			}
		}
	}
	return nil, false
}
