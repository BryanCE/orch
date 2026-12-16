package apigen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// markOptionalStrings marks each optional property of the document's component schemas whose value is
// a string, so oapi-codegen writes it as a string and not a pointer to one. A string property is a
// string schema, or a $ref to a component that is one: an enum or an id. The empty string and an
// absent key mean the same thing to the reader, so the field is left out of an encoding when it is
// empty. A property that admits null keeps its pointer or its Patch, and so does any other optional
// type: for a boolean or a number the zero value is a value of its own.
func markOptionalStrings(spec *openapi3.T) error {
	return eachSchema(spec, func(_ string, node *openapi3.Schema) error {
		for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
			property := node.Properties[key]
			if slices.Contains(node.Required, key) || !isPlainString(spec, property) {
				continue
			}
			setExtension(&property.Extensions, "x-go-type-skip-optional-pointer", true)
		}
		return nil
	})
}

// isPlainString says whether a property is a string that does not admit null and has no Go type of
// its own already.
func isPlainString(spec *openapi3.T, property *openapi3.SchemaRef) bool {
	node, plain := plainSchema(spec, property)
	if !plain {
		return false
	}
	_, named := node.Extensions["x-go-type"]
	return !named && node.Type.Is("string")
}

// eachNamedProperty calls visit with each property that the set names, of the required keys or of the
// optional ones, in key order. The path is the component name, a dot, then the key.
func eachNamedProperty(spec *openapi3.T, names schemaNames, required bool, visit func(path string, property *openapi3.SchemaRef) error) error {
	return eachSchema(spec, func(path string, node *openapi3.Schema) error {
		for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
			if !names.reaches(path+"."+key) || slices.Contains(node.Required, key) != required {
				continue
			}
			if err := visit(path+"."+key, node.Properties[key]); err != nil {
				return err
			}
		}
		return nil
	})
}

// markOptionalValues marks each optional property of the document's component schemas that holds a
// number, an integer or a boolean, whose zero value is a value of its own, so oapi-codegen writes it as
// an Optional that an encoding leaves out when absent, and not a pointer.
func markOptionalValues(spec *openapi3.T, names schemaNames) error {
	return eachNamedProperty(spec, names, false, func(_ string, property *openapi3.SchemaRef) error {
		markAbsentValue(property)
		return nil
	})
}

// markNullValues marks each required property of the document's component schemas that admits null,
// so oapi-codegen writes it as an Optional that an encoding writes as null when absent, and not a pointer.
func markNullValues(spec *openapi3.T, names schemaNames) error {
	return eachNamedProperty(spec, names, true, func(path string, property *openapi3.SchemaRef) error {
		if err := markNullValue(spec, property); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}

// markPresentWhenEmpty marks each optional property the set names: a string becomes an Optional, and
// an encoding leaves the property out only when it is absent, not when it is empty.
func markPresentWhenEmpty(spec *openapi3.T, names schemaNames) error {
	return eachNamedProperty(spec, names, false, func(_ string, property *openapi3.SchemaRef) error {
		if isPlainString(spec, property) {
			markGoValue(&property.Extensions, "Optional[string]")
		}
		setExtension(&property.Extensions, "x-omitzero", true)
		setExtension(&property.Extensions, "x-omitempty", false)
		return nil
	})
}

// markAbsentValue marks an optional property that holds a number, an integer or a boolean.
func markAbsentValue(property *openapi3.SchemaRef) {
	goType, scalar := scalarGoType(property)
	if !scalar {
		return
	}
	markGoValue(&property.Extensions, "Optional["+goType+"]")
	setExtension(&property.Extensions, "x-omitzero", true)
	setExtension(&property.Extensions, "x-omitempty", false)
}

// markNullValue marks a required property that admits null beside a string, a number, an integer or a
// boolean as an Optional of its non-null type.
func markNullValue(spec *openapi3.T, property *openapi3.SchemaRef) error {
	alternative, nullable := nullableAlternative(property)
	if !nullable {
		return nil
	}
	if node, plain := plainSchema(spec, alternative); !plain || !isScalar(node) {
		return nil
	}
	goType, named, err := patchedGoType(alternative)
	if err != nil || !named {
		return err
	}
	markGoValue(&property.Value.Extensions, "Optional["+goType+"]")
	return nil
}

// isScalar says whether a schema has a JSON type whose Go value is one plain value.
func isScalar(node *openapi3.Schema) bool {
	return slices.ContainsFunc([]string{"string", "number", "integer", "boolean"}, node.Type.Is)
}

// plainSchema is the schema a reference holds, or the component it names, when it has one JSON type and
// no union.
func plainSchema(spec *openapi3.T, sref *openapi3.SchemaRef) (*openapi3.Schema, bool) {
	if sref == nil {
		return nil, false
	}
	node := sref.Value
	if name, ok := componentName(sref.Ref); ok {
		component := spec.Components.Schemas[name]
		if component == nil {
			return nil, false
		}
		node = component.Value
	}
	if node == nil || node.Type == nil || len(node.AnyOf)+len(node.OneOf)+len(node.AllOf) > 0 {
		return nil, false
	}
	return node, true
}

// markGoValue gives a property the Go type goType, held by value and not behind a pointer.
func markGoValue(set *extensionSet, goType string) {
	setExtension(set, "x-go-type", goType)
	setExtension(set, "x-go-type-skip-optional-pointer", true)
}

// scalarGoType is the type of an inline number, integer or boolean property that names no type of its own.
func scalarGoType(property *openapi3.SchemaRef) (string, bool) {
	if property == nil || property.Ref != "" || property.Value == nil {
		return "", false
	}
	node := property.Value
	if _, named := node.Extensions["x-go-type"]; named || node.Enum != nil || node.Const != nil {
		return "", false
	}
	switch {
	case node.Type.Is("number"):
		return "float64", true
	case node.Type.Is("integer"):
		return "int64", true
	case node.Type.Is("boolean"):
		return "bool", true
	}
	return "", false
}
