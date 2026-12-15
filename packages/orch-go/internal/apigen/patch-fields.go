package apigen

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
)

// markPatchFields marks each optional nullable property of the document's component schemas, and of
// every schema nested in them, so oapi-codegen writes it as a Patch. A property is optional when the
// required list of its object leaves it out, and nullable when its schema admits null. The mark is
// three extensions on the property's schema. x-go-type is Patch[T], where T is the Go type of the
// non-null alternative. x-go-type-skip-optional-pointer keeps the field from taking a pointer.
// x-omitzero gives its JSON tag omitzero, so a kept Patch is left out of an encoding. T is string,
// float64, int64 or bool for the JSON types of those names, the Go name of a component for a $ref,
// and a slice of any of those for an array. Any other alternative has no Go name to give, so the
// pass returns an error that names the property. The TypeScript shape must name it with .meta({ id }).
func markPatchFields(spec *openapi3.T) error {
	return eachSchema(spec, func(path string, node *openapi3.Schema) error {
		for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
			if slices.Contains(node.Required, key) {
				continue
			}
			if err := markPatch(path+"."+key, node.Properties[key]); err != nil {
				return err
			}
		}
		return nil
	})
}

// jsonValueRef is the reference to the component that is any JSON value.
const jsonValueRef = "#/components/schemas/JsonValue"

// markPatch marks the property at where when it admits null. It does nothing to any other property.
func markPatch(where string, property *openapi3.SchemaRef) error {
	if property.Ref == jsonValueRef {
		// Any JSON value admits null itself, so an optional one has three states: left out, null, a value.
		if property.Extensions == nil {
			property.Extensions = map[string]any{}
		}
		property.Extensions["x-go-type"] = "Patch[JsonValue]"
		property.Extensions["x-go-type-skip-optional-pointer"] = true
		property.Extensions["x-omitzero"] = true
		return nil
	}
	alternative, nullable := nullableAlternative(property)
	if !nullable {
		return nil
	}
	goType, named, err := patchedGoType(alternative)
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if !named {
		return fmt.Errorf("%s is optional and nullable, so it is written as a Patch, but its non-null value is not a string, number, integer, boolean, a component reference or an array of those, so it has no Go type name. The TypeScript shape must name it with .meta({ id })", where)
	}
	node := property.Value
	if node.Extensions == nil {
		node.Extensions = map[string]any{}
	}
	node.Extensions["x-go-type"] = "Patch[" + goType + "]"
	node.Extensions["x-go-type-skip-optional-pointer"] = true
	node.Extensions["x-omitzero"] = true
	return nil
}

// nullableAlternative is the non-null alternative of a property, and whether the property admits null.
// A property admits null when its type list holds null beside one other type, or when its anyOf or
// oneOf holds a {"type":"null"} member beside one other schema. A $ref admits no null of its own.
func nullableAlternative(property *openapi3.SchemaRef) (*openapi3.SchemaRef, bool) {
	if property.Ref != "" || property.Value == nil {
		return nil, false
	}
	node := property.Value
	if node.Type.Includes("null") && len(*node.Type) == 2 {
		other := slices.DeleteFunc(slices.Clone(*node.Type), func(each string) bool { return each == "null" })
		alternative := *node
		alternative.Type = &openapi3.Types{other[0]}
		return &openapi3.SchemaRef{Value: &alternative}, true
	}
	for _, options := range []openapi3.SchemaRefs{node.AnyOf, node.OneOf} {
		if len(options) != 2 {
			continue
		}
		for index, option := range options {
			if isNullSchema(option) {
				return options[1-index], true
			}
		}
	}
	return nil, false
}

// isNullSchema says whether a schema is {"type":"null"}.
func isNullSchema(sref *openapi3.SchemaRef) bool {
	return sref.Ref == "" && sref.Value != nil && sref.Value.Type.Is("null")
}

// patchedGoType is the Go type of a Patch's value, the non-null alternative of its property. It reports
// false when the alternative has no Go type name: an inline object, an enum, a union or an inline array
// of those.
func patchedGoType(alternative *openapi3.SchemaRef) (string, bool, error) {
	if alternative.Ref != "" {
		component, ok := strings.CutPrefix(alternative.Ref, componentPrefix)
		if !ok {
			return "", false, nil
		}
		return codegen.SchemaNameToTypeName(component), true, nil
	}
	node := alternative.Value
	if node != nil {
		if extension, exists := node.Extensions["x-go-type"]; exists {
			named, ok := extension.(string)
			if !ok {
				return "", false, fmt.Errorf("x-go-type extension has type %T, want string", extension)
			}
			return named, true, nil
		}
	}
	if node == nil || node.Enum != nil || node.Const != nil || len(node.AnyOf)+len(node.OneOf)+len(node.AllOf) > 0 {
		return "", false, nil
	}
	switch {
	case node.Type.Is("string"):
		return "string", true, nil
	case node.Type.Is("number"):
		return "float64", true, nil
	case node.Type.Is("integer"):
		return "int64", true, nil
	case node.Type.Is("boolean"):
		return "bool", true, nil
	case node.Type.Is("array") && node.Items != nil:
		element, ok, err := patchedGoType(node.Items)
		if err != nil {
			return "", false, err
		}
		if !ok {
			return "", false, nil
		}
		return "[]" + element, true, nil
	}
	return "", false, nil
}
