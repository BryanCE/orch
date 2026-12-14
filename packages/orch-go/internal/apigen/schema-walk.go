package apigen

import (
	"maps"
	"slices"
	"strings"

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

// componentName is the name of the component a $ref names, and whether it names one.
func componentName(ref string) (string, bool) {
	return strings.CutPrefix(ref, componentPrefix)
}

// eachSchemaRef calls visit on every schema reference of the document: the properties, items,
// alternatives and map values of each component schema and of each schema nested in one, and the
// schemas of the paths' parameters, request bodies and responses. A reference is visited and not followed.
func eachSchemaRef(spec *openapi3.T, visit func(ref *openapi3.SchemaRef)) {
	var walk func(ref *openapi3.SchemaRef)
	walk = func(ref *openapi3.SchemaRef) {
		if ref == nil {
			return
		}
		visit(ref)
		if ref.Ref != "" || ref.Value == nil {
			return
		}
		node := ref.Value
		for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
			walk(node.Properties[key])
		}
		walk(node.Items)
		if node.AdditionalProperties.Schema != nil {
			walk(node.AdditionalProperties.Schema)
		}
		for _, list := range []openapi3.SchemaRefs{node.PrefixItems, node.AnyOf, node.OneOf, node.AllOf} {
			for _, each := range list {
				walk(each)
			}
		}
	}
	if spec.Components != nil {
		for _, name := range slices.Sorted(maps.Keys(spec.Components.Schemas)) {
			if component := spec.Components.Schemas[name]; component != nil && component.Value != nil {
				walk(&openapi3.SchemaRef{Value: component.Value})
			}
		}
	}
	if spec.Paths == nil {
		return
	}
	for _, item := range spec.Paths.Map() {
		for _, parameter := range item.Parameters {
			walkParameter(parameter, walk)
		}
		for _, operation := range item.Operations() {
			for _, parameter := range operation.Parameters {
				walkParameter(parameter, walk)
			}
			if operation.RequestBody != nil && operation.RequestBody.Value != nil {
				walkContent(operation.RequestBody.Value.Content, walk)
			}
			if operation.Responses == nil {
				continue
			}
			for _, response := range operation.Responses.Map() {
				if response.Value != nil {
					walkContent(response.Value.Content, walk)
				}
			}
		}
	}
}

func walkParameter(parameter *openapi3.ParameterRef, walk func(*openapi3.SchemaRef)) {
	if parameter != nil && parameter.Value != nil {
		walk(parameter.Value.Schema)
	}
}

func walkContent(content openapi3.Content, walk func(*openapi3.SchemaRef)) {
	for _, media := range content {
		walk(media.Schema)
	}
}
