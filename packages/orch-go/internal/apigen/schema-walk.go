package apigen

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// eachSchema calls visit on every component schema of the document and on every schema nested in
// one: its properties, its items and its alternatives, in a fixed order. A $ref is not followed:
// the component it names is visited on its own. The path names the schema for an error message.
func eachSchema(spec *openapi3.T, visit func(path string, node *openapi3.Schema) error) error {
	if spec.Components == nil {
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Components.Schemas)) {
		if err := eachNestedSchema(name, spec.Components.Schemas[name], visit); err != nil {
			return err
		}
	}
	return nil
}

// eachNestedSchema visits the schema at path, then the schemas nested in it.
func eachNestedSchema(path string, sref *openapi3.SchemaRef, visit func(path string, node *openapi3.Schema) error) error {
	if sref == nil || sref.Ref != "" || sref.Value == nil {
		return nil
	}
	node := sref.Value
	if err := visit(path, node); err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
		if err := eachNestedSchema(path+"."+key, node.Properties[key], visit); err != nil {
			return err
		}
	}
	if err := eachNestedSchema(path+"[]", node.Items, visit); err != nil {
		return err
	}
	for _, list := range []openapi3.SchemaRefs{node.AnyOf, node.OneOf, node.AllOf} {
		for _, each := range list {
			if err := eachNestedSchema(path, each, visit); err != nil {
				return err
			}
		}
	}
	return nil
}
