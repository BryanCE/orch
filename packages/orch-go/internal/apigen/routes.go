package apigen

import (
	"bytes"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// route is one RPC method and the REST route that reaches it, read from one operation of paths.
type route struct {
	Method   string
	Verb     string
	Path     string
	Tag      string
	Summary  string
	Internal bool
	Stream   bool
	Fields   []field
}

// field is one top-level field of a method's params: its name, and how a query value for it is
// converted. Kind is "number", "boolean" or "text"; Array marks a field that takes every value of a
// repeated query key.
type field struct {
	Name  string
	Kind  string
	Array bool
}

// componentSchemas is the components section of a document, with its named schemas of type T.
type componentSchemas[T any] struct {
	Schemas map[string]T `json:"schemas"`
}

// isOperationVerb reports whether key, a key under a path item, names an operation. Every other key is skipped.
func isOperationVerb(key string) bool {
	switch key {
	case "get", "post", "put", "patch", "delete":
		return true
	}
	return false
}

// members calls each for every member of a JSON object, in the order its keys appear.
func members(data *schema.Value, each func(key string, value *schema.Value) error) error {
	if data == nil || data.Kind != schema.Object {
		return fmt.Errorf("want a JSON object")
	}
	for _, key := range data.Keys {
		if err := each(key, data.Fields[key]); err != nil {
			return err
		}
	}
	return nil
}

// routesOf reads one route per operation of the document, in document order: paths in the order they
// appear, and within a path its verbs in the order they appear. Each route carries the fields its
// operation's params declare.
func routesOf(data []byte) ([]route, error) {
	document, err := schema.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("read paths: %w", err)
	}
	if document.Kind != schema.Object {
		return nil, fmt.Errorf("read paths: want a JSON object")
	}
	paths := document.Get("paths")
	if paths == nil {
		return nil, nil
	}
	schemas := document.Get("components").Get("schemas")
	if schemas == nil {
		schemas = &schema.Value{Kind: schema.Object, Fields: map[string]*schema.Value{}}
	}
	var routes []route
	err = members(paths, func(path string, item *schema.Value) error {
		return members(item, func(verb string, operation *schema.Value) error {
			if !isOperationVerb(verb) {
				return nil
			}
			r, err := routeOf(path, verb, operation, schemas)
			if err != nil {
				return err
			}
			routes = append(routes, r)
			return nil
		})
	})
	return routes, err
}

// routeOf is the route of one operation. Its method is its operationId, and an operation without an
// operationId, a tag or a summary is an error naming its path and verb.
func routeOf(path, verb string, op, schemas *schema.Value) (route, error) {
	method := op.Text("operationId")
	tags := op.Get("tags")
	if method == "" {
		return route{}, fmt.Errorf("%s %s has no operationId", verb, path)
	}
	if tags == nil || tags.Kind != schema.Array || len(tags.Items) == 0 {
		return route{}, fmt.Errorf("%s %s has no tags", verb, path)
	}
	if tags.Items[0].Kind != schema.String {
		return route{}, fmt.Errorf("%s %s has a non-string tag", verb, path)
	}
	summary := op.Text("summary")
	if summary == "" {
		return route{}, fmt.Errorf("%s %s has no summary", verb, path)
	}
	internal := op.Get("x-internal")
	fields, err := fieldsOf(op, schemas)
	if err != nil {
		return route{}, fmt.Errorf("%s %s: %w", verb, path, err)
	}
	return route{
		Method:   method,
		Verb:     verb,
		Path:     path,
		Tag:      tags.Items[0].Str,
		Summary:  summary,
		Internal: internal != nil && internal.Kind == schema.Bool && internal.Bool,
		Stream:   op.Get("responses").Get("200").Get("content").Get("application/x-ndjson") != nil,
		Fields:   fields,
	}, nil
}

// fieldsOf is the fields an operation's params declare: its query parameters, then the top-level
// properties of its JSON body, each once, sorted by name.
func fieldsOf(op, schemas *schema.Value) ([]field, error) {
	byName := map[string]field{}
	parameters := op.Get("parameters")
	if parameters != nil && parameters.Kind == schema.Array {
		for _, parameter := range parameters.Items {
			if parameter.Text("in") == "query" {
				name := parameter.Text("name")
				kind, array, err := fieldKind(parameter.Get("schema"), schemas)
				if err != nil {
					return nil, err
				}
				byName[name] = field{Name: name, Kind: kind, Array: array}
			}
		}
	}
	body := deref(op.Get("requestBody").Get("content").Get("application/json").Get("schema"), schemas)
	properties := body.Get("properties")
	if properties != nil && properties.Kind == schema.Object {
		for _, name := range properties.Keys {
			kind, array, err := fieldKind(properties.Get(name), schemas)
			if err != nil {
				return nil, err
			}
			byName[name] = field{Name: name, Kind: kind, Array: array}
		}
	}
	fields := make([]field, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		fields = append(fields, byName[name])
	}
	return fields, nil
}

// deref follows $ref to component schemas until the node is not a reference.
func deref(node, schemas *schema.Value) *schema.Value {
	for range len(schemas.Fields) + 1 {
		ref := node.Text("$ref")
		if !strings.HasPrefix(ref, componentPrefix) {
			return node
		}
		node = schemas.Get(strings.TrimPrefix(ref, componentPrefix))
	}
	return node
}

// fieldKind is how a query value for a field of this schema is converted, read through references
// and through a null alternative, as the TypeScript reads through optional, default, nullable and
// readonly wrappers.
func fieldKind(node, schemas *schema.Value) (string, bool, error) {
	node = deref(node, schemas)
	for _, key := range []string{"anyOf", "oneOf"} {
		variants := node.Get(key)
		if variants == nil || variants.Kind != schema.Array {
			continue
		}
		var real []*schema.Value
		for _, variant := range variants.Items {
			if deref(variant, schemas).Text("type") != "null" {
				real = append(real, variant)
			}
		}
		if len(real) == 1 {
			return fieldKind(real[0], schemas)
		}
		return "text", false, nil
	}
	typeName, err := jsonType(node.Get("type"))
	if err != nil {
		return "", false, err
	}
	if kind, ok := map[string]string{"integer": "number", "number": "number", "boolean": "boolean"}[typeName]; ok {
		return kind, false, nil
	}
	if typeName == "array" {
		return arrayFieldKind(node, schemas)
	}
	return "text", false, nil
}

func arrayFieldKind(node, schemas *schema.Value) (string, bool, error) {
	items := node.Get("items")
	if items != nil && items.Kind == schema.Object {
		kind, _, err := fieldKind(items, schemas)
		return kind, true, err
	}
	return "text", true, nil
}

// jsonType is a schema's type: the string, or the one entry of a type list that is not "null".
func jsonType(raw *schema.Value) (string, error) {
	if raw == nil {
		return "", nil
	}
	switch raw.Kind {
	case schema.String:
		return raw.Str, nil
	case schema.Array:
		found := ""
		for _, item := range raw.Items {
			if item.Kind == schema.String && item.Str != "null" {
				if found != "" {
					return "", nil
				}
				found = item.Str
			}
		}
		return found, nil
	case schema.Bool:
		return "", fmt.Errorf("type has kind Bool")
	case schema.Null:
		return "", fmt.Errorf("type has kind Null")
	case schema.Number:
		return "", fmt.Errorf("type has kind Number")
	case schema.Object:
		return "", fmt.Errorf("type has kind Object")
	}
	return "", fmt.Errorf("type has unknown kind %d", raw.Kind)
}

// routesSource declares every RPC method's name and its route, in the order of the document's paths.
// Two methods whose names give the same Go constant are an error.
func routesSource(data []byte) ([]byte, error) {
	routes, err := routesOf(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString(header)
	fmt.Fprintf(&out, "package %s\n\n", packageName)
	out.WriteString("// RPCMethod is the name of one RPC method.\ntype RPCMethod string\n\n")
	if len(routes) > 0 {
		out.WriteString("const (\n")
		owner := map[string]string{}
		for _, r := range routes {
			name := "RPCMethod" + pascal(r.Method)
			if previous, taken := owner[name]; taken {
				return nil, fmt.Errorf("the methods %q and %q both give the constant %s", previous, r.Method, name)
			}
			owner[name] = r.Method
			fmt.Fprintf(&out, "\t%s RPCMethod = %q\n", name, r.Method)
		}
		out.WriteString(")\n\n")
	}
	out.WriteString("// Route is one RPC method's REST route. Internal marks a call only orchd or a harness bridge makes.\n// Stream marks a method that keeps its response open and pushes lines after its reply.\n")
	out.WriteString("// Fields is every top-level field of the method's params, sorted by name.\n")
	out.WriteString("type Route struct {\n\tMethod   RPCMethod\n\tVerb     string\n\tPath     string\n\tTag      string\n\tSummary  string\n\tInternal bool\n\tStream   bool\n\tFields   []RouteField\n}\n\n")
	out.WriteString("// RouteField is one field of a method's params and how a query value for it is converted: Kind is\n// \"number\", \"boolean\" or \"text\", and Array marks a field that takes every value of a repeated key.\n")
	out.WriteString("type RouteField struct {\n\tName  string\n\tKind  string\n\tArray bool\n}\n\n")
	out.WriteString("// Routes is every method's route, in the order of the document's paths.\n")
	if len(routes) == 0 {
		out.WriteString("var Routes = []Route{}\n")
		return format.Source(out.Bytes())
	}
	out.WriteString("var Routes = []Route{\n")
	for _, r := range routes {
		fmt.Fprintf(&out, "\t{Method: %q, Verb: %q, Path: %q, Tag: %q, Summary: %q, Internal: %t, Stream: %t, Fields: []RouteField{", r.Method, r.Verb, r.Path, r.Tag, r.Summary, r.Internal, r.Stream)
		for i, f := range r.Fields {
			if i > 0 {
				out.WriteString(", ")
			}
			fmt.Fprintf(&out, "{Name: %q, Kind: %q, Array: %t}", f.Name, f.Kind, f.Array)
		}
		out.WriteString("}},\n")
	}
	out.WriteString("}\n")
	return format.Source(out.Bytes())
}
