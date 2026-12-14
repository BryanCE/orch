package apigen

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// orderExtension is the extension oapi-codegen reads to lay out a struct's fields.
const orderExtension = "x-order"

// markFieldOrder gives every property of every component schema its place in the document's own key
// order. oapi-codegen lays a struct out by that place, and encoding/json writes fields in struct
// order, so Go writes an object's keys in the order the TypeScript schema declares them: the order
// zod writes them in. Without it a struct is laid out by name, and every command that prints a
// generated value would have to order its keys by hand.
//
// kin-openapi holds properties in a map, so the order comes from document, the same file read with
// its key order kept. The two trees are walked together.
func markFieldOrder(spec *openapi3.T, document *schema.Value) {
	if spec.Components == nil {
		return
	}
	schemas := document.Get("components").Get("schemas")
	for name, ref := range spec.Components.Schemas {
		orderFields(schemas.Get(name), ref)
	}
}

// orderFields marks the properties of one schema and of every schema written inside it. A $ref is
// left alone: the component it names is marked where it is declared.
func orderFields(written *schema.Value, ref *openapi3.SchemaRef) {
	if written == nil || ref == nil || ref.Ref != "" || ref.Value == nil {
		return
	}
	node := ref.Value
	properties := written.Get("properties")
	if properties != nil {
		for place, key := range properties.Keys {
			property := node.Properties[key]
			if property == nil {
				continue
			}
			if property.Extensions == nil {
				property.Extensions = map[string]any{}
			}
			// oapi-codegen reads the place as the float64 a YAML or JSON number decodes to.
			property.Extensions[orderExtension] = float64(place)
			orderFields(properties.Fields[key], property)
		}
	}
	orderFields(written.Get("items"), node.Items)
	orderFields(written.Get("additionalProperties"), node.AdditionalProperties.Schema)
	for key, list := range map[string]openapi3.SchemaRefs{"anyOf": node.AnyOf, "oneOf": node.OneOf, "allOf": node.AllOf} {
		alternatives := written.Get(key)
		if alternatives == nil {
			continue
		}
		for index, each := range list {
			if index < len(alternatives.Items) {
				orderFields(alternatives.Items[index], each)
			}
		}
	}
}
