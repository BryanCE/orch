package apigen

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// discriminator is the OpenAPI discriminator of a tagged union: the property that names the variant, and
// the component schema of each name.
type discriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping"`
}

// sealedSource is sealed.gen.go: each tagged union of the document as a sealed Go interface. The JSON tag
// is read once, by Variant at the boundary; the rest of the code type-switches over the variants.
func sealedSource(data []byte) ([]byte, error) {
	return componentsSource(data, []string{"fmt"}, writeSealedUnion)
}

// writeSealedUnion writes the sealed interface of the union called name, its marker method on each variant,
// and its Variant method. A schema that is not a tagged union writes nothing.
func writeSealedUnion(body *bytes.Buffer, name string, schemas map[string]schemaNode) error {
	union := schemas[name]
	if len(union.OneOf) == 0 || union.Discriminator == nil {
		return nil
	}
	tags := slices.Sorted(maps.Keys(union.Discriminator.Mapping))
	sealed, marker := name+"Variant", "is"+name
	fmt.Fprintf(body, "// %s is one variant of %s. A type switch over it names each variant.\n//\n//sumtype:decl\ntype %s interface{ %s() }\n\n", sealed, name, sealed, marker)
	variants := map[string]bool{}
	for _, tag := range tags {
		variant := strings.TrimPrefix(union.Discriminator.Mapping[tag], componentPrefix)
		if !variants[variant] {
			variants[variant] = true
			fmt.Fprintf(body, "func (%s) %s() {}\n", variant, marker)
		}
	}
	fmt.Fprintf(body, "\n// Variant is the variant of t that its %q names.\nfunc (t %s) Variant() (%s, error) {\n", union.Discriminator.PropertyName, name, sealed)
	body.WriteString("\ttag, err := t.Discriminator()\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\tswitch tag {\n")
	for _, tag := range tags {
		fmt.Fprintf(body, "\tcase %q:\n\t\treturn t.As%s()\n", tag, strings.TrimPrefix(union.Discriminator.Mapping[tag], componentPrefix))
	}
	fmt.Fprintf(body, "\t}\n\treturn nil, fmt.Errorf(\"%s: no variant has the %s %%q\", tag)\n}\n\n", name, union.Discriminator.PropertyName)
	return nil
}
