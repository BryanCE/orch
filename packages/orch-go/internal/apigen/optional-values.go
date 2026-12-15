package apigen

import (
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
			if property.Extensions == nil {
				property.Extensions = map[string]any{}
			}
			property.Extensions["x-go-type-skip-optional-pointer"] = true
		}
		return nil
	})
}

// isPlainString says whether a property is a string that does not admit null and has no Go type of
// its own already.
func isPlainString(spec *openapi3.T, property *openapi3.SchemaRef) bool {
	if property == nil {
		return false
	}
	node := property.Value
	if name, ok := componentName(property.Ref); ok {
		component := spec.Components.Schemas[name]
		if component == nil {
			return false
		}
		node = component.Value
	}
	if node == nil || len(node.AnyOf)+len(node.OneOf)+len(node.AllOf) > 0 {
		return false
	}
	_, named := node.Extensions["x-go-type"]
	return !named && node.Type.Is("string")
}
