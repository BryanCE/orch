package apigen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// componentPrefix is the $ref prefix of a component schema.
const componentPrefix = "#/components/schemas/"

// schemaNode is the part of a JSON Schema node that the tagged unions read.
type schemaNode struct {
	Ref        string                `json:"$ref"`
	Type       json.RawMessage       `json:"type"`
	Const      json.RawMessage       `json:"const"`
	Enum       []json.RawMessage     `json:"enum"`
	Required   []string              `json:"required"`
	Properties map[string]schemaNode `json:"properties"`
	OneOf      []schemaNode          `json:"oneOf"`
	AnyOf      []schemaNode          `json:"anyOf"`
}

// union is one tagged union: its component name, its tag property, and each variant's Go type and
// the literals it holds of the tag.
type union struct {
	name     string
	tag      string
	variants []variant
}

// variant is one variant of a union.
type variant struct {
	goType   string
	ref      bool
	literals []string
}

// unionsSource writes the Kind methods, the named accessors, and the tag aliases and constructors of
// every tagged union in the document, sorted by name. A union with no tag property is skipped.
func unionsSource(data []byte, passes passSet) ([]byte, error) {
	taken := map[string]bool{}
	helper := false
	schemas, err := readSchemas(data)
	if err != nil {
		return nil, err
	}
	sealed := map[string]union{}
	if passes.sealedUnions {
		if sealed, err = sealedUnions(schemas); err != nil {
			return nil, err
		}
	}
	imports := []string{"encoding/json"}
	if len(sealed) > 0 {
		imports = []string{"encoding/json", "fmt"}
	}
	return componentsSource(data, imports, func(body *bytes.Buffer, name string, schemas map[string]schemaNode) error {
		found, ok, err := unionOf(name, schemas)
		if err != nil || !ok {
			return err
		}
		declared, err := declaresKind(found, schemas)
		if err != nil {
			return err
		}
		if _, isSealed := sealed[name]; isSealed {
			if err := writeSealedUnion(body, found, declared, schemas, taken); err != nil {
				return err
			}
			if !helper {
				helper = true
				writeTaggedJSON(body)
			}
			return nil
		}
		constructed, err := writeUnion(body, found, declared, schemas, taken)
		if err != nil {
			return err
		}
		if constructed && !helper {
			helper = true
			writeTaggedJSON(body)
		}
		return nil
	})
}

// writeTaggedJSON writes taggedJSON, the one helper every union constructor calls. It is written once
// per generated file.
func writeTaggedJSON(out *bytes.Buffer) {
	out.WriteString(`// taggedJSON is value as JSON with its tag key set to literal.
func taggedJSON[T any](value T, tag string, literal string) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	text, err := json.Marshal(literal)
	if err != nil {
		return nil, err
	}
	fields[tag] = text
	return json.Marshal(fields)
}

`)
}

// readSchemas is the components.schemas of a document, each as the part of a JSON Schema the unions read.
func readSchemas(data []byte) (map[string]schemaNode, error) {
	var document struct {
		Components componentSchemas[schemaNode] `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("read components.schemas: %w", err)
	}
	return document.Components.Schemas, nil
}

// componentsSource is one generated file of the package: what write gives for each component schema,
// in name order, under the header. imports are the packages the body needs, imported only when the body
// is not empty.
func componentsSource(data []byte, imports []string, write func(body *bytes.Buffer, name string, schemas map[string]schemaNode) error) ([]byte, error) {
	schemas, err := readSchemas(data)
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		if err := write(&body, name, schemas); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	out.WriteString(header)
	fmt.Fprintf(&out, "package %s\n\n", Package)
	if len(imports) == 1 && body.Len() > 0 {
		fmt.Fprintf(&out, "import %q\n\n", imports[0])
	} else if len(imports) > 1 && body.Len() > 0 {
		out.WriteString("import (\n")
		for _, imported := range imports {
			fmt.Fprintf(&out, "\t%q\n", imported)
		}
		out.WriteString(")\n\n")
	}
	out.Write(body.Bytes())
	return format.Source(out.Bytes())
}

// unionOf is the tagged union named name, if it is one. A component is a union when it has oneOf,
// else anyOf, with two or more variants.
func unionOf(name string, schemas map[string]schemaNode) (union, bool, error) {
	node := schemas[name]
	variants := node.OneOf
	if len(variants) == 0 {
		variants = node.AnyOf
	}
	if len(variants) < 2 {
		return union{}, false, nil
	}
	resolved := make([]schemaNode, len(variants))
	for i, item := range variants {
		r, err := resolve(item, schemas)
		if err != nil {
			return union{}, false, fmt.Errorf("union %s: %w", name, err)
		}
		resolved[i] = r
	}
	var tags []string
	var tagValues [][]string
	for _, property := range slices.Sorted(maps.Keys(resolved[0].Properties)) {
		values, ok, err := tagLiterals(property, resolved, schemas)
		if err != nil {
			return union{}, false, fmt.Errorf("union %s: %w", name, err)
		}
		if ok {
			tags = append(tags, property)
			tagValues = values
		}
	}
	switch {
	case len(tags) == 0:
		return union{}, false, nil
	case len(tags) > 1:
		return union{}, false, fmt.Errorf("union %s has more than one tag: %s", name, strings.Join(tags, ", "))
	}
	found := union{name: name, tag: tags[0], variants: make([]variant, len(variants))}
	for i, v := range variants {
		goType := name + strconv.Itoa(i)
		if v.Ref != "" {
			goType = strings.TrimPrefix(v.Ref, componentPrefix)
		}
		found.variants[i] = variant{goType: goType, ref: v.Ref != "", literals: tagValues[i]}
	}
	return found, true, nil
}

// tagLiterals is what each resolved variant holds of property, when property is a tag of the
// union: every variant has it in properties and has literals for it, and no literal appears in two
// variants. The literals are per variant, in variant order.
func tagLiterals(property string, resolved []schemaNode, schemas map[string]schemaNode) ([][]string, bool, error) {
	all := make([][]string, len(resolved))
	owner := map[string]int{}
	for i, node := range resolved {
		if _, has := node.Properties[property]; !has {
			return nil, false, nil
		}
		values, err := literals(node, property, schemas)
		if err != nil {
			return nil, false, err
		}
		if len(values) == 0 {
			return nil, false, nil
		}
		for _, value := range values {
			if previous, seen := owner[value]; seen && previous != i {
				return nil, false, nil
			}
			owner[value] = i
		}
		all[i] = values
	}
	return all, true, nil
}

// literals are the values a variant holds for property: the one const when it is a JSON string,
// else every enum entry when all are JSON strings. A variant is an object that requires the
// property, and the property is a string.
func literals(item schemaNode, property string, schemas map[string]schemaNode) ([]string, error) {
	node, err := resolve(item, schemas)
	if err != nil {
		return nil, err
	}
	if text, ok := jsonString(node.Type); !ok || text != "object" {
		return nil, nil
	}
	if !slices.Contains(node.Required, property) {
		return nil, nil
	}
	prop, err := resolve(node.Properties[property], schemas)
	if err != nil {
		return nil, err
	}
	if text, ok := jsonString(prop.Type); !ok || text != "string" {
		return nil, nil
	}
	if text, ok := jsonString(prop.Const); ok {
		return []string{text}, nil
	}
	var values []string
	for _, raw := range prop.Enum {
		text, ok := jsonString(raw)
		if !ok {
			return nil, nil
		}
		values = append(values, text)
	}
	return values, nil
}

// resolve follows $ref to component schemas until the node is not a reference.
func resolve(node schemaNode, schemas map[string]schemaNode) (schemaNode, error) {
	seen := map[string]bool{}
	for strings.HasPrefix(node.Ref, componentPrefix) {
		name := strings.TrimPrefix(node.Ref, componentPrefix)
		next, ok := schemas[name]
		if !ok {
			return schemaNode{}, fmt.Errorf("unknown component %s", name)
		}
		if seen[name] {
			return schemaNode{}, fmt.Errorf("component %s refers to itself", name)
		}
		seen[name] = true
		node = next
	}
	return node, nil
}

// jsonString is raw as a JSON string, when it is one.
func jsonString(raw json.RawMessage) (string, bool) {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`)) {
		return "", false
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", false
	}
	return text, true
}

// declaresKind reports whether the document itself declares the union's tag type: a component
// named <union>Kind. oapi-codegen writes that type and its constants, under the names writeUnion
// would use, so the union declares neither. Such a component must be a string enum of exactly the
// union's literals.
func declaresKind(u union, schemas map[string]schemaNode) (bool, error) {
	node, ok := schemas[u.name+"Kind"]
	if !ok {
		return false, nil
	}
	var want, have []string
	for _, v := range u.variants {
		want = append(want, v.literals...)
	}
	for _, raw := range node.Enum {
		if text, ok := jsonString(raw); ok {
			have = append(have, text)
		}
	}
	slices.Sort(want)
	slices.Sort(have)
	if !slices.Equal(want, have) {
		return false, fmt.Errorf("union %s: the component %sKind holds %v, and the union's `%s` tag holds %v", u.name, u.name, have, u.tag, want)
	}
	return true, nil
}

// writeUnion writes the tag type and its constants, unless the document declares them, then the
// Kind method, one accessor per literal of each variant that oapi-codegen does not already write, and
// for each variant with one tag literal an alias named by the literal and a constructor that sets the
// tag. taken holds every name the file declares so far, and it is extended with the names written here.
// It reports whether a constructor was written, which needs taggedJSON in the file.
func writeUnion(out *bytes.Buffer, u union, declared bool, schemas map[string]schemaNode, taken map[string]bool) (bool, error) {
	kind := u.name + "Kind"
	taken[kind] = true
	if !declared {
		writeKindType(out, u, kind)
	}
	fmt.Fprintf(out, "// Kind reads the `%s` tag of the variant t holds.\n", u.tag)
	fmt.Fprintf(out, "func (t %s) Kind() (%s, error) {\n\tvar tag struct {\n\t\tValue %s `json:\"%s\"`\n\t}\n", u.name, kind, kind, u.tag)
	out.WriteString("\terr := json.Unmarshal(t.union, &tag)\n\treturn tag.Value, err\n}\n\n")
	for i, v := range u.variants {
		for _, literal := range v.literals {
			accessor := "As" + pascal(literal)
			if accessor == "As"+v.goType {
				continue
			}
			for j, other := range u.variants {
				if j != i && accessor == "As"+other.goType {
					return false, fmt.Errorf("union %s: the accessor As%s for %q is already another variant's", u.name, pascal(literal), literal)
				}
			}
			fmt.Fprintf(out, "// %s is t as its `%s` variant.\nfunc (t %s) %s() (%s, error) { return t.As%s() }\n\n", accessor, literal, u.name, accessor, v.goType, v.goType)
		}
	}
	constructed := false
	var multi []string
	for _, v := range u.variants {
		if len(v.literals) > 1 {
			multi = append(multi, v.goType+" holds "+strings.Join(v.literals, ", "))
			continue
		}
		literal := v.literals[0]
		alias, err := writeVariantAlias(out, u, v, literal, schemas, taken)
		if err != nil {
			return false, err
		}
		ctor := "New" + alias
		if err := claimName(u, literal, ctor, schemas, taken); err != nil {
			return false, err
		}
		fmt.Fprintf(out, "// %s is a %s holding its `%s` variant, with the tag set.\nfunc %s(v %s) (%s, error) {\n\tvar t %s\n\traw, err := taggedJSON(v, %q, %q)\n\tif err != nil {\n\t\treturn t, err\n\t}\n\treturn t, t.UnmarshalJSON(raw)\n}\n\n", ctor, u.name, literal, ctor, alias, u.name, u.name, u.tag, literal)
		constructed = true
	}
	if len(multi) > 0 {
		fmt.Fprintf(out, "// %s has no alias or constructor for variants with more than one tag literal: %s.\n\n", u.name, strings.Join(multi, "; "))
	}
	return constructed, nil
}

// writeKindType writes the tag type of u and one constant for each literal of each variant.
func writeKindType(out *bytes.Buffer, u union, kind string) {
	fmt.Fprintf(out, "// %s is the `%s` tag of %s: the variant it holds.\ntype %s string\n\nconst (\n", kind, u.tag, u.name, kind)
	for _, v := range u.variants {
		for _, literal := range v.literals {
			fmt.Fprintf(out, "\t%s%s %s = %q\n", kind, pascal(literal), kind, literal)
		}
	}
	out.WriteString(")\n\n")
}

// writeVariantAlias names the variant v of u by one of its literals: `type UnionLiteral = Variant`. A
// shape the document already names that way, as AgentReadResult is, makes the name take the Variant
// suffix, and a variant the document already names as the union names it needs no second name. It
// returns the name.
func writeVariantAlias(out *bytes.Buffer, u union, v variant, literal string, schemas map[string]schemaNode, taken map[string]bool) (string, error) {
	alias := u.name + pascal(literal)
	if alias != v.goType {
		if _, held := schemas[alias]; held || taken[alias] {
			alias += "Variant"
		}
	}
	if alias == v.goType {
		return alias, nil
	}
	if err := claimName(u, literal, alias, schemas, taken); err != nil {
		return "", err
	}
	fmt.Fprintf(out, "// %s is the `%s` variant of %s.\ntype %s = %s\n\n", alias, literal, u.name, alias, v.goType)
	return alias, nil
}

// claimName reserves name for the alias or constructor of one literal of u. It fails when a component
// schema or an earlier declaration in the file already holds name.
func claimName(u union, literal string, name string, schemas map[string]schemaNode, taken map[string]bool) error {
	if _, ok := schemas[name]; ok || taken[name] {
		return fmt.Errorf("union %s: the literal %q needs the name %s, which is already taken", u.name, literal, name)
	}
	taken[name] = true
	return nil
}
