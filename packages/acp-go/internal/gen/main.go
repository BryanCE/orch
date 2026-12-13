// Command gen generates the Go wire types of the Agent Client Protocol from the
// vendored JSON schema.
//
// It reads schema/schema.json and writes types_gen.go and zz_codec_gen.go in the
// module root. types_gen.go holds one struct per object definition and one named
// string type per string enum. zz_codec_gen.go holds the JSON codecs: each
// object type decodes leniently where the schema says so, keeps unknown keys in
// Extra, and encodes known members followed by Extra. Union definitions are not
// generated; the generated codecs call the unmarshal<Union> and marshal<Union>
// functions that unions.go provides for them.
//
// With -check the command writes nothing and exits non-zero when a generated
// file differs from what the schema produces.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// typeSet is a JSON Schema "type": one name, or an array of names that may
// include "null".
type typeSet []string

func (t *typeSet) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*t = typeSet{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("type must be a string or an array of strings: %w", err)
	}
	*t = many
	return nil
}

// nullable reports whether the set admits null.
func (t typeSet) nullable() bool {
	for _, name := range t {
		if name == "null" {
			return true
		}
	}
	return false
}

// base returns the first type that is not null, or "" when there is none.
func (t typeSet) base() string {
	for _, name := range t {
		if name != "null" {
			return name
		}
	}
	return ""
}

// nullOnly reports whether the set is exactly null.
func (t typeSet) nullOnly() bool { return len(t) > 0 && t.base() == "" }

// node is one JSON Schema object, as far as the generator reads it.
type node struct {
	Description          string            `json:"description"`
	Type                 typeSet           `json:"type"`
	Format               string            `json:"format"`
	Const                json.RawMessage   `json:"const"`
	Enum                 []json.RawMessage `json:"enum"`
	Ref                  string            `json:"$ref"`
	Items                *node             `json:"items"`
	Properties           map[string]*node  `json:"properties"`
	Required             []string          `json:"required"`
	AdditionalProperties json.RawMessage   `json:"additionalProperties"`
	AnyOf                []*node           `json:"anyOf"`
	OneOf                []*node           `json:"oneOf"`
	AllOf                []*node           `json:"allOf"`
	Default              json.RawMessage   `json:"default"`
	DefaultOnError       bool              `json:"x-deserialize-default-on-error"`
	SkipInvalidItems     bool              `json:"x-deserialize-skip-invalid-items"`
	DefaultOnNull        bool              `json:"x-deserialize-default-on-null"`
	DocsIgnore           bool              `json:"x-docs-ignore"`
}

type schemaDoc struct {
	Defs map[string]*node `json:"$defs"`
}

// constString returns the string a node pins with "const", or "".
func (n *node) constString() string {
	var s string
	if len(n.Const) == 0 || json.Unmarshal(n.Const, &s) != nil {
		return ""
	}
	return s
}

// additional returns the schema of the values of an object used as a map. It
// reports false when additionalProperties is absent, a boolean or false.
func (n *node) additional() (*node, bool) {
	trimmed := bytes.TrimSpace(n.AdditionalProperties)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false
	}
	var inner node
	if err := json.Unmarshal(trimmed, &inner); err != nil {
		return nil, false
	}
	return &inner, true
}

// hasDefault reports whether the node declares a non-null default.
func (n *node) hasDefault() bool {
	d := bytes.TrimSpace(n.Default)
	return len(d) > 0 && string(d) != "null"
}

// handWritten lists the definitions the generator leaves to hand-written code.
// Error is declared in jsonrpc.go. The others are objects or unions with a shape
// no field table expresses, so unions.go declares them.
var handWritten = setOf(
	"CreateElicitationRequest",
	"CreateElicitationResponse",
	"Error",
	"SessionConfigOption",
	"SessionNotification",
	"SetSessionConfigOptionRequest",
)

// namedTypes lists the string identifier types meta.go declares by hand. A field
// of such a type keeps the named type.
var namedTypes = setOf(
	"AuthMethodId",
	"CompactionId",
	"ElicitationId",
	"MessageId",
	"PermissionOptionId",
	"SessionConfigGroupId",
	"SessionConfigId",
	"SessionConfigValueId",
	"SessionId",
	"SessionModeId",
	"TerminalId",
	"ToolCallId",
)

// patchTypes lists the object types whose optional nullable fields are patches:
// absent, null and a value all differ, so they are Nullable.
var patchTypes = setOf(
	"CompactionUpdate",
	"SessionInfoUpdate",
	"ToolCallUpdate",
)

// setOf returns the set of the given names.
func setOf(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// aliasFor returns the Go type that stands for a definition the generator does
// not generate: the request id is the package's ID, and an elicitation content
// value is kept as raw JSON.
func aliasFor(name string) (goType, bool) {
	switch name {
	case "ElicitationContentValue":
		return rawType, true
	case "RequestId":
		return goType{expr: "ID", kind: tStruct}, true
	}
	return goType{}, false
}

type defKind int

const (
	kindRaw defKind = iota
	kindSkip
	kindHand
	kindAlias
	kindNamed
	kindEnum
	kindObject
	kindUnion
	kindPrimitive
)

type tkind int

const (
	tScalar tkind = iota
	tStruct
	tUnion
	tSlice
	tMap
	tRaw
)

// goType is a resolved Go type.
type goType struct {
	expr  string
	kind  tkind
	elem  *goType // item type of a slice, value type of a map with a typed value
	union string  // definition name of a union
}

var rawType = goType{expr: "json.RawMessage", kind: tRaw}

type shape int

const (
	shValue shape = iota
	shPointer
	shNullable
)

type field struct {
	key, name, doc string
	t              goType
	required       bool
	nullable       bool
	lenient        bool
	skipInvalid    bool
	nullEmpty      bool
	hasDefault     bool
	shape          shape
}

func (f *field) goTypeString() string {
	switch f.shape {
	case shPointer:
		return "*" + f.t.expr
	case shNullable:
		return "Nullable[" + f.t.expr + "]"
	}
	return f.t.expr
}

func (f *field) tag() string {
	switch {
	case f.required:
		return f.key
	case f.shape == shNullable:
		return f.key + ",omitzero"
	}
	return f.key + ",omitempty"
}

type generator struct {
	defs   map[string]*node
	kinds  map[string]defKind
	types  strings.Builder
	codecs strings.Builder
}

func main() {
	check := flag.Bool("check", false, "write nothing; exit non-zero when a generated file differs")
	dir := flag.String("dir", ".", "module root holding schema/schema.json")
	flag.Parse()
	if err := run(*dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir string, check bool) error {
	input, err := os.ReadFile(filepath.Join(dir, "schema", "schema.json"))
	if err != nil {
		return err
	}
	out, err := Generate(input)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(out))
	for name := range out {
		names = append(names, name)
	}
	sort.Strings(names)
	var stale []string
	for _, name := range names {
		path := filepath.Join(dir, name)
		if check {
			actual, readErr := os.ReadFile(path)
			if readErr != nil || !bytes.Equal(actual, out[name]) {
				stale = append(stale, name)
			}
			continue
		}
		if err := os.WriteFile(path, out[name], 0o644); err != nil {
			return err
		}
	}
	if len(stale) > 0 {
		return fmt.Errorf("generated files differ from the schema: %s; run go generate", strings.Join(stale, ", "))
	}
	return nil
}

// Generate returns the formatted Go source files for a JSON schema document,
// keyed by file name. The output depends only on the input.
func Generate(input []byte) (map[string][]byte, error) {
	var doc schemaDoc
	if err := json.Unmarshal(input, &doc); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if len(doc.Defs) == 0 {
		return nil, fmt.Errorf("schema has no $defs")
	}
	g := &generator{defs: doc.Defs, kinds: map[string]defKind{}}
	names := make([]string, 0, len(doc.Defs))
	for name, d := range doc.Defs {
		names = append(names, name)
		g.kinds[name] = classify(name, d)
	}
	sort.Strings(names)
	for _, name := range names {
		d := g.defs[name]
		var err error
		switch g.kinds[name] {
		case kindEnum:
			g.emitEnum(name, d)
		case kindObject:
			err = g.emitObject(name, d)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	typesSrc := withHeader(g.types.String())
	codecSrc := withHeader(g.codecs.String())
	formattedTypes, err := format.Source([]byte(typesSrc))
	if err != nil {
		return nil, fmt.Errorf("format types: %w", err)
	}
	formattedCodecs, err := format.Source([]byte(codecSrc))
	if err != nil {
		return nil, fmt.Errorf("format codecs: %w", err)
	}
	return map[string][]byte{"types_gen.go": formattedTypes, "zz_codec_gen.go": formattedCodecs}, nil
}

// withHeader prefixes a generated body with the generated-code marker, the
// package clause and the imports the body uses.
func withHeader(body string) string {
	var b strings.Builder
	b.WriteString("// Code generated by internal/gen; DO NOT EDIT.\n\npackage acp\n\n")
	var imports []string
	if strings.Contains(body, "json.RawMessage") {
		imports = append(imports, "encoding/json")
	}
	if strings.Contains(body, "fmt.Errorf(") {
		imports = append(imports, "fmt")
	}
	if len(imports) > 0 {
		b.WriteString("import (\n")
		for _, name := range imports {
			fmt.Fprintf(&b, "\t%q\n", name)
		}
		b.WriteString(")\n\n")
	}
	b.WriteString(body)
	return b.String()
}

// isAlias reports whether aliasFor knows name.
func isAlias(name string) bool {
	_, ok := aliasFor(name)
	return ok
}

// classify decides what the generator does with one definition.
func classify(name string, d *node) defKind {
	switch {
	case handWritten[name]:
		return kindHand
	case isAlias(name):
		return kindAlias
	case d.DocsIgnore:
		return kindSkip
	case namedTypes[name]:
		return kindNamed
	case isStringEnum(d):
		return kindEnum
	case d.Type.base() == "object":
		return kindObject
	case len(d.OneOf)+len(d.AnyOf) > 0:
		return kindUnion
	case d.Type.base() != "":
		return kindPrimitive
	}
	return kindRaw
}

// isStringEnum reports whether d is a string enum: either a plain "enum" list or
// oneOf/anyOf branches that are all strings, some with a const. A branch with no
// const is the catch-all of an open enum.
func isStringEnum(d *node) bool {
	if d.Type.base() == "string" && len(d.Enum) > 0 {
		return true
	}
	branches := append(append([]*node{}, d.OneOf...), d.AnyOf...)
	if len(branches) == 0 || d.Type.base() == "object" {
		return false
	}
	consts := 0
	for _, b := range branches {
		if b.Type.base() != "string" || b.Ref != "" || len(b.Properties) > 0 || len(b.AllOf) > 0 {
			return false
		}
		if b.constString() != "" {
			consts++
		}
	}
	return consts > 0
}

type enumValue struct{ value, doc string }

// enumValues lists the values of a string enum in schema order.
func enumValues(d *node) []enumValue {
	var out []enumValue
	for _, raw := range d.Enum {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			out = append(out, enumValue{value: s})
		}
	}
	for _, b := range append(append([]*node{}, d.OneOf...), d.AnyOf...) {
		if s := b.constString(); s != "" {
			out = append(out, enumValue{value: s, doc: b.Description})
		}
	}
	return out
}

func (g *generator) emitEnum(name string, d *node) {
	values := enumValues(d)
	t := &g.types
	writeDoc(t, "", name, "is the ACP "+name+" string type.", d.Description)
	fmt.Fprintf(t, "type %s string\n\nconst (\n", name)
	for _, v := range values {
		if v.doc != "" {
			writeComment(t, "\t", v.doc)
		} else {
			fmt.Fprintf(t, "\t// %s%s is the value %q.\n", name, exported(v.value), v.value)
		}
		fmt.Fprintf(t, "\t%s%s %s = %q\n", name, exported(v.value), name, v.value)
	}
	fmt.Fprintf(t, ")\n\n// IsKnown reports whether v is one of the values the schema lists.\n// Decoding accepts any string, so callers that care check IsKnown.\nfunc (v %s) IsKnown() bool {\n\tswitch v {\n\tcase ", name)
	for i, v := range values {
		if i > 0 {
			t.WriteString(", ")
		}
		fmt.Fprintf(t, "%s%s", name, exported(v.value))
	}
	t.WriteString(":\n\t\treturn true\n\t}\n\treturn false\n}\n\n")
}

// writeDoc writes a doc comment that opens with a generated sentence about name
// and continues with the schema's description.
func writeDoc(b *strings.Builder, indent, name, lead, description string) {
	fmt.Fprintf(b, "%s// %s %s\n", indent, name, lead)
	if strings.TrimSpace(description) != "" {
		fmt.Fprintf(b, "%s//\n", indent)
		writeComment(b, indent, description)
	}
}

// writeComment writes text as a block of line comments.
func writeComment(b *strings.Builder, indent, text string) {
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			fmt.Fprintf(b, "%s//\n", indent)
		} else {
			fmt.Fprintf(b, "%s// %s\n", indent, line)
		}
	}
}

// resolve turns a property schema into a Go type and reports whether it admits
// null.
func (g *generator) resolve(n *node) (goType, bool, error) {
	nullable := n.Type.nullable()
	switch {
	case n.Ref != "":
		t, err := g.ref(n.Ref)
		return t, nullable, err
	case len(n.AllOf) == 1:
		t, inner, err := g.resolve(n.AllOf[0])
		return t, nullable || inner, err
	case len(n.AnyOf) > 0 || len(n.OneOf) > 0:
		var live []*node
		for _, b := range append(append([]*node{}, n.AnyOf...), n.OneOf...) {
			if b.Type.nullOnly() {
				nullable = true
				continue
			}
			live = append(live, b)
		}
		if len(live) == 1 {
			t, inner, err := g.resolve(live[0])
			return t, nullable || inner, err
		}
		return rawType, nullable, nil
	}
	t, err := g.inline(n)
	return t, nullable, err
}

// ref resolves a $ref to a definition.
func (g *generator) ref(ref string) (goType, error) {
	name, ok := strings.CutPrefix(ref, "#/$defs/")
	if !ok {
		return goType{}, fmt.Errorf("unsupported $ref %q", ref)
	}
	d, ok := g.defs[name]
	if !ok {
		return goType{}, fmt.Errorf("unresolved $ref %q", ref)
	}
	switch g.kinds[name] {
	case kindAlias:
		t, _ := aliasFor(name)
		return t, nil
	case kindObject, kindHand:
		return goType{expr: name, kind: tStruct}, nil
	case kindEnum, kindNamed:
		return goType{expr: name, kind: tScalar}, nil
	case kindUnion:
		return goType{expr: name, kind: tUnion, union: name}, nil
	case kindPrimitive:
		return g.inline(d)
	}
	return rawType, nil
}

// inline resolves a schema that declares its own type.
func (g *generator) inline(n *node) (goType, error) {
	switch n.Type.base() {
	case "string":
		return goType{expr: "string", kind: tScalar}, nil
	case "integer":
		switch n.Format {
		case "int32", "int64", "uint16", "uint32", "uint64":
			return goType{expr: n.Format, kind: tScalar}, nil
		case "":
			return goType{expr: "int64", kind: tScalar}, nil
		}
		return goType{}, fmt.Errorf("unsupported integer format %q", n.Format)
	case "number":
		return goType{expr: "float64", kind: tScalar}, nil
	case "boolean":
		return goType{expr: "bool", kind: tScalar}, nil
	case "array":
		elem := rawType
		if n.Items != nil {
			e, _, err := g.resolve(n.Items)
			if err != nil {
				return goType{}, err
			}
			elem = e
		}
		return goType{expr: "[]" + elem.expr, kind: tSlice, elem: &elem}, nil
	case "object":
		if len(n.Properties) > 0 {
			return goType{}, fmt.Errorf("inline object with properties is not supported")
		}
		if value, ok := n.additional(); ok {
			e, _, err := g.resolve(value)
			if err != nil {
				return goType{}, err
			}
			if e.kind != tRaw {
				return goType{expr: "map[string]" + e.expr, kind: tMap, elem: &e}, nil
			}
		}
		return goType{expr: "map[string]json.RawMessage", kind: tMap}, nil
	case "":
		return rawType, nil
	}
	return goType{}, fmt.Errorf("unsupported type %q", n.Type.base())
}

// buildField resolves one property of an object definition.
func (g *generator) buildField(object, key string, p *node, required bool) (*field, error) {
	f := &field{
		key:         key,
		name:        fieldName(key),
		doc:         p.Description,
		required:    required,
		lenient:     p.DefaultOnError,
		skipInvalid: p.SkipInvalidItems,
		nullEmpty:   p.DefaultOnNull,
		hasDefault:  p.hasDefault(),
	}
	if key == "_meta" {
		f.t = goType{expr: "Meta", kind: tMap}
		f.nullable = true
		f.shape = shValue
		return f, nil
	}
	t, nullable, err := g.resolve(p)
	if err != nil {
		return nil, fmt.Errorf("field %s: %w", key, err)
	}
	f.t, f.nullable = t, nullable
	switch {
	case !required && patchTypes[object] && (nullable || t.kind == tRaw):
		f.shape = shNullable
	case required && nullable && (t.kind == tScalar || t.kind == tStruct):
		f.shape = shPointer
	case required:
		f.shape = shValue
	case t.kind == tSlice || t.kind == tMap || t.kind == tRaw || t.kind == tUnion:
		f.shape = shValue
	case f.hasDefault:
		f.shape = shValue
	default:
		f.shape = shPointer
	}
	return f, nil
}

func (g *generator) emitObject(name string, d *node) error {
	required := map[string]bool{}
	for _, key := range d.Required {
		required[key] = true
	}
	keys := make([]string, 0, len(d.Properties))
	for key := range d.Properties {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if (keys[i] == "_meta") != (keys[j] == "_meta") {
			return keys[j] == "_meta"
		}
		return keys[i] < keys[j]
	})
	fields := make([]*field, 0, len(keys))
	for _, key := range keys {
		f, err := g.buildField(name, key, d.Properties[key], required[key])
		if err != nil {
			return err
		}
		fields = append(fields, f)
	}
	g.writeStruct(name, d, fields)
	g.writeUnmarshal(name, fields)
	g.writeMarshal(name, fields)
	return nil
}

func (g *generator) writeStruct(name string, d *node, fields []*field) {
	t := &g.types
	writeDoc(t, "", name, "is the ACP "+name+" object type.", d.Description)
	fmt.Fprintf(t, "type %s struct {\n", name)
	for _, f := range fields {
		if strings.TrimSpace(f.doc) != "" {
			writeComment(t, "\t", f.doc)
		} else {
			fmt.Fprintf(t, "\t// %s is the %q member.\n", f.name, f.key)
		}
		fmt.Fprintf(t, "\t%s %s `json:%q`\n", f.name, f.goTypeString(), f.tag())
	}
	t.WriteString("\t// Extra holds the members of the JSON object that the schema does not define,\n")
	t.WriteString("\t// so a decoded value encodes back without losing them.\n")
	t.WriteString("\tExtra Extra `json:\"-\"`\n}\n\n")
}

func (g *generator) writeUnmarshal(name string, fields []*field) {
	c := &g.codecs
	fmt.Fprintf(c, "// UnmarshalJSON decodes %s from JSON. Members the schema marks lenient that\n", name)
	fmt.Fprintf(c, "// fail to decode are left at their zero value, array items that fail are\n")
	fmt.Fprintf(c, "// dropped where the schema says so, and unknown members are kept in Extra.\n")
	fmt.Fprintf(c, "func (v *%s) UnmarshalJSON(data []byte) error {\n", name)
	fmt.Fprintf(c, "fields, err := codecObject(data)\nif err != nil {\nreturn fmt.Errorf(\"acp: %s: %%w\", err)\n}\n", name)
	fmt.Fprintf(c, "*v = %s{}\nif fields == nil {\nreturn nil\n}\n", name)
	var required []string
	for _, f := range fields {
		if f.required {
			required = append(required, strconv.Quote(f.key))
		}
	}
	if len(required) > 0 {
		fmt.Fprintf(c, "for _, key := range [...]string{%s} {\nif _, ok := fields[key]; !ok {\nreturn fmt.Errorf(\"acp: %s: missing required field %%q\", key)\n}\n}\n", strings.Join(required, ", "), name)
	}
	for _, f := range fields {
		c.WriteString(unmarshalStmt(name, f))
	}
	c.WriteString("if len(fields) > 0 {\nv.Extra = Extra(fields)\n}\nreturn nil\n}\n\n")
}

// unmarshalStmt returns the statements that decode one member.
func unmarshalStmt(object string, f *field) string {
	target := "v." + f.name
	var assign string
	switch f.shape {
	case shPointer:
		assign = target + " = &x"
	case shNullable:
		assign = target + " = Some(x)"
	default:
		assign = target + " = x"
	}
	decode := fmt.Sprintf("x, err := %s(raw)\n", decExpr(f.t, f.skipInvalid))
	if f.lenient {
		decode += fmt.Sprintf("if err == nil {\n%s\n}\n", assign)
	} else {
		decode += fmt.Sprintf("if err != nil {\nreturn fmt.Errorf(\"acp: %s.%s: %%w\", err)\n}\n%s\n", object, f.key, assign)
	}
	body := decode
	if (!f.required || f.nullable) && (f.t.kind != tRaw || f.shape == shNullable) {
		var onNull string
		switch {
		case f.shape == shNullable:
			onNull = fmt.Sprintf("%s = Null[%s]()", target, f.t.expr)
		case f.nullEmpty && (f.t.kind == tSlice || f.t.kind == tMap):
			onNull = fmt.Sprintf("%s = %s{}", target, f.t.expr)
		}
		if onNull == "" {
			body = fmt.Sprintf("if !codecIsNull(raw) {\n%s}\n", decode)
		} else {
			body = fmt.Sprintf("if codecIsNull(raw) {\n%s\n} else {\n%s}\n", onNull, decode)
		}
	}
	return fmt.Sprintf("if raw, ok := fields[%q]; ok {\ndelete(fields, %q)\n%s}\n", f.key, f.key, body)
}

func (g *generator) writeMarshal(name string, fields []*field) {
	c := &g.codecs
	fmt.Fprintf(c, "// MarshalJSON encodes %s as JSON: the members the schema defines, then Extra.\n", name)
	fmt.Fprintf(c, "func (v %s) MarshalJSON() ([]byte, error) {\nw := newObjWriter()\n", name)
	for _, f := range fields {
		c.WriteString(marshalStmt(f))
	}
	c.WriteString("w.extra(v.Extra)\nreturn w.finish()\n}\n\n")
}

// marshalStmt returns the statements that encode one member.
func marshalStmt(f *field) string {
	get := "v." + f.name
	enc := encExpr(f.t)
	put := func(value string) string {
		return fmt.Sprintf("putField(w, %q, %s, %s)", f.key, value, enc)
	}
	switch f.shape {
	case shNullable:
		return fmt.Sprintf("if %s.Set {\nif %s.Null {\nw.put(%q, []byte(\"null\"))\n} else {\n%s\n}\n}\n", get, get, f.key, put(get+".Value"))
	case shPointer:
		if f.required {
			return fmt.Sprintf("if %s != nil {\n%s\n} else {\nw.put(%q, []byte(\"null\"))\n}\n", get, put("*"+get), f.key)
		}
		return fmt.Sprintf("if %s != nil {\n%s\n}\n", get, put("*"+get))
	}
	if f.required {
		return put(get) + "\n"
	}
	var cond string
	switch f.t.kind {
	case tSlice, tMap, tRaw:
		cond = "len(" + get + ") > 0"
	case tUnion:
		cond = get + " != nil"
	default:
		cond = "!isZeroValue(" + get + ")"
	}
	return fmt.Sprintf("if %s {\n%s\n}\n", cond, put(get))
}

// decExpr returns a Go expression of type func([]byte) (T, error) that decodes a
// value of type t.
func decExpr(t goType, skipInvalid bool) string {
	switch t.kind {
	case tUnion:
		return "unmarshal" + t.union
	case tSlice:
		return "decodeSliceOf(" + decExpr(*t.elem, false) + ", " + strconv.FormatBool(skipInvalid) + ")"
	case tMap:
		if t.elem != nil {
			return "decodeMapOf(" + decExpr(*t.elem, false) + ")"
		}
	}
	return "decodeValue[" + t.expr + "]"
}

// encExpr returns a Go expression of type func(T) ([]byte, error) that encodes a
// value of type t.
func encExpr(t goType) string {
	switch t.kind {
	case tUnion:
		return "marshal" + t.union
	case tSlice:
		return "encodeSliceOf(" + encExpr(*t.elem) + ")"
	case tMap:
		if t.elem != nil {
			return "encodeMapOf(" + encExpr(*t.elem) + ")"
		}
	}
	return "encodeValue[" + t.expr + "]"
}

// fieldName returns the Go field name for a JSON member name.
func fieldName(key string) string {
	if key == "_meta" {
		return "Meta"
	}
	name := exported(key)
	for _, pair := range [][2]string{{"Id", "ID"}, {"Uri", "URI"}, {"Url", "URL"}} {
		if strings.HasSuffix(name, pair[0]) {
			return strings.TrimSuffix(name, pair[0]) + pair[1]
		}
	}
	return name
}

// exported turns a snake_case, kebab-case or camelCase word into an exported Go
// identifier part by capitalising each word.
func exported(s string) string {
	var out strings.Builder
	upper := true
	for _, r := range s {
		if r == '_' || r == '-' {
			upper = true
			continue
		}
		if upper {
			out.WriteString(strings.ToUpper(string(r)))
			upper = false
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
