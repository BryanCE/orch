package apigen

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// sealedUnions is each tagged union written as a sealed interface instead of the struct oapi-codegen
// makes of it. A union is sealed when every variant is a component that holds exactly one literal of the
// tag, and no variant is already one of an earlier sealed union, because a variant has one Kind. Any
// other union stays the struct.
func sealedUnions(schemas map[string]schemaNode) (map[string]union, error) {
	sealed := map[string]union{}
	owner := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		found, ok, err := unionOf(name, schemas)
		if err != nil {
			return nil, err
		}
		if !ok || !canSeal(found, owner) {
			continue
		}
		for _, v := range found.variants {
			owner[v.goType] = name
		}
		sealed[name] = found
	}
	return sealed, nil
}

// canSeal says whether every variant of u is a component with one tag literal and none belongs to
// another sealed union.
func canSeal(u union, owner map[string]string) bool {
	for _, v := range u.variants {
		if !v.ref || len(v.literals) != 1 || owner[v.goType] != "" {
			return false
		}
	}
	return true
}

// fieldName is the Go name of the struct a field of u holds: the interface, and the JSON it reads and writes.
func fieldName(u union) string { return u.name + "Field" }

// sealUnions makes every use of a sealed union in the spec a use of its field type, and drops the
// union's own component, so oapi-codegen writes no struct for it. A use is a $ref to the component.
func sealUnions(spec *openapi3.T, sealed map[string]union) {
	if len(sealed) == 0 {
		return
	}
	eachSchemaRef(spec, func(ref *openapi3.SchemaRef) {
		name, ok := componentName(ref.Ref)
		u, isSealed := sealed[name]
		if !ok || !isSealed {
			return
		}
		ref.Ref = ""
		ref.Extensions = nil
		ref.Value = &openapi3.Schema{Extensions: map[string]any{"x-go-type": fieldName(u)}}
	})
	for name, u := range sealed {
		renameKindTags(spec, u)
		delete(spec.Components.Schemas, name)
	}
}

// renameKindTags gives the tag field of each variant of u the Go name Tag when the tag is `kind`: the
// field Kind would clash with the method Kind that every variant gets.
func renameKindTags(spec *openapi3.T, u union) {
	if pascal(u.tag) != "Kind" {
		return
	}
	for _, v := range u.variants {
		if property := spec.Components.Schemas[v.goType].Value.Properties[u.tag]; property != nil {
			if property.Extensions == nil {
				property.Extensions = map[string]any{}
			}
			property.Extensions["x-go-name"] = "Tag"
		}
	}
}

// writeSealedUnion writes the tag type and its constants unless the document declares them, then the
// interface, a Kind method on each variant, the name of each variant by its literal, DecodeX and
// MarshalX, and the field type that carries the union inside a struct.
func writeSealedUnion(out *bytes.Buffer, u union, declared bool, schemas map[string]schemaNode, taken map[string]bool) error {
	kind := u.name + "Kind"
	taken[kind] = true
	if !declared {
		writeKindType(out, u, kind)
	}
	fmt.Fprintf(out, "// %s is one variant of the union, told apart by its `%s` tag. Only the variants named below implement it.\ntype %s interface {\n\tKind() %s\n\tis%s()\n}\n\n", u.name, u.tag, u.name, kind, u.name)
	for _, v := range u.variants {
		literal := v.literals[0]
		fmt.Fprintf(out, "// Kind is the `%s` tag of %s.\nfunc (%s) Kind() %s { return %s%s }\n\nfunc (%s) is%s() {}\n\n", literal, v.goType, v.goType, kind, kind, pascal(literal), v.goType, u.name)
		if _, err := writeVariantAlias(out, u, v, literal, schemas, taken); err != nil {
			return err
		}
	}
	writeSealedCodec(out, u, kind)
	return nil
}

// writeSealedCodec writes DecodeX, MarshalX and the field type of one sealed union.
func writeSealedCodec(out *bytes.Buffer, u union, kind string) {
	fmt.Fprintf(out, "// Decode%s reads the variant of raw that its `%s` tag names.\nfunc Decode%s(raw json.RawMessage) (%s, error) {\n\tvar tag struct {\n\t\tValue %s `json:\"%s\"`\n\t}\n\tif err := json.Unmarshal(raw, &tag); err != nil {\n\t\treturn nil, err\n\t}\n\tswitch tag.Value {\n", u.name, u.tag, u.name, u.name, kind, u.tag)
	for _, v := range u.variants {
		fmt.Fprintf(out, "\tcase %s%s:\n\t\tvar variant %s\n\t\tif err := json.Unmarshal(raw, &variant); err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t\treturn variant, nil\n", kind, pascal(v.literals[0]), v.goType)
	}
	fmt.Fprintf(out, "\t}\n\treturn nil, fmt.Errorf(\"%s: no variant has %s %%q\", tag.Value)\n}\n\n", u.name, u.tag)
	fmt.Fprintf(out, "// Marshal%s is value as JSON with its `%s` tag set, or null for no variant.\nfunc Marshal%s(value %s) ([]byte, error) {\n\tif value == nil {\n\t\treturn []byte(\"null\"), nil\n\t}\n\treturn taggedJSON(value, %q, string(value.Kind()))\n}\n\n", u.name, u.tag, u.name, u.name, u.tag)
	field := fieldName(u)
	fmt.Fprintf(out, "// %s holds a %s in a struct, and reads and writes it as the variant its tag names.\ntype %s struct {\n\t%s\n}\n\n", field, u.name, field, u.name)
	fmt.Fprintf(out, "// MarshalJSON writes the variant the field holds.\nfunc (f %s) MarshalJSON() ([]byte, error) { return Marshal%s(f.%s) }\n\n", field, u.name, u.name)
	fmt.Fprintf(out, "// UnmarshalJSON reads the variant the tag names.\nfunc (f *%s) UnmarshalJSON(raw []byte) error {\n\tif string(raw) == \"null\" {\n\t\tf.%s = nil\n\t\treturn nil\n\t}\n\tvariant, err := Decode%s(raw)\n\tif err != nil {\n\t\treturn err\n\t}\n\tf.%s = variant\n\treturn nil\n}\n\n", field, u.name, u.name, u.name)
}
