package apigen

import (
	"fmt"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// flattenTuples rewrites each array the document writes as a tuple of one repeated item type as an
// array of that type, so the generated field is a typed slice and not a slice of any. The length
// the tuple fixes stays in the schema the validator reads. A tuple of differing item types has no
// one Go item type, so the pass returns an error that names it.
func flattenTuples(spec *openapi3.T) error {
	return eachSchema(spec, func(path string, node *openapi3.Schema) error {
		if len(node.PrefixItems) == 0 {
			return nil
		}
		first := node.PrefixItems[0]
		for _, item := range node.PrefixItems[1:] {
			if !sameItem(first, item) {
				return fmt.Errorf("%s is a tuple of differing item types, which has no one Go item type. Write it as an object with named fields", path)
			}
		}
		node.Items = first
		node.PrefixItems = nil
		return nil
	})
}

// sameItem says whether two tuple items name the same component or the same primitive type.
func sameItem(a, b *openapi3.SchemaRef) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Ref != "" || b.Ref != "" {
		return a.Ref == b.Ref
	}
	if a.Value == nil || b.Value == nil || a.Value.Type == nil || b.Value.Type == nil {
		return false
	}
	return slices.Equal(a.Value.Type.Slice(), b.Value.Type.Slice()) && a.Value.Format == b.Value.Format
}
