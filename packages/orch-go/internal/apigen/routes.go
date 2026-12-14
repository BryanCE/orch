package apigen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"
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

// operation is the part of an OpenAPI operation that names a method, declares its params, and marks
// it internal or streamed.
type operation struct {
	OperationID string   `json:"operationId"`
	Tags        []string `json:"tags"`
	Summary     string   `json:"summary"`
	Internal    bool     `json:"x-internal"`
	Parameters  []struct {
		Name   string         `json:"name"`
		In     string         `json:"in"`
		Schema map[string]any `json:"schema"`
	} `json:"parameters"`
	RequestBody struct {
		Content map[string]struct {
			Schema map[string]any `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content map[string]json.RawMessage `json:"content"`
	} `json:"responses"`
}

// isOperationVerb reports whether key, a key under a path item, names an operation. Every other key is skipped.
func isOperationVerb(key string) bool {
	switch key {
	case "get", "post", "put", "patch", "delete":
		return true
	}
	return false
}

// members calls each for every member of the JSON object data, in the order the object lists them.
func members(data []byte, each func(key string, value json.RawMessage) error) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := open.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("want a JSON object, got %v", open)
	}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return fmt.Errorf("an object key is %v, not a string", token)
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		if err := each(key, value); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

// routesOf reads one route per operation of the document, in document order: paths in the order they
// appear, and within a path its verbs in the order they appear. Each route carries the fields its
// operation's params declare.
func routesOf(data []byte) ([]route, error) {
	var document struct {
		Paths      json.RawMessage                  `json:"paths"`
		Components componentSchemas[map[string]any] `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("read paths: %w", err)
	}
	if len(document.Paths) == 0 {
		return nil, nil
	}
	schemas := document.Components.Schemas
	var routes []route
	err := members(document.Paths, func(path string, item json.RawMessage) error {
		return members(item, func(verb string, raw json.RawMessage) error {
			if !isOperationVerb(verb) {
				return nil
			}
			var op operation
			if err := json.Unmarshal(raw, &op); err != nil {
				return fmt.Errorf("read %s %s: %w", verb, path, err)
			}
			r, err := routeOf(path, verb, op, schemas)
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
func routeOf(path, verb string, op operation, schemas map[string]map[string]any) (route, error) {
	switch {
	case op.OperationID == "":
		return route{}, fmt.Errorf("%s %s has no operationId", verb, path)
	case len(op.Tags) == 0:
		return route{}, fmt.Errorf("%s %s has no tags", verb, path)
	case op.Summary == "":
		return route{}, fmt.Errorf("%s %s has no summary", verb, path)
	}
	_, stream := op.Responses["200"].Content["application/x-ndjson"]
	return route{
		Method:   op.OperationID,
		Verb:     verb,
		Path:     path,
		Tag:      op.Tags[0],
		Summary:  op.Summary,
		Internal: op.Internal,
		Stream:   stream,
		Fields:   fieldsOf(op, schemas),
	}, nil
}

// fieldsOf is the fields an operation's params declare: its query parameters, then the top-level
// properties of its JSON body, each once, sorted by name.
func fieldsOf(op operation, schemas map[string]map[string]any) []field {
	byName := map[string]field{}
	for _, parameter := range op.Parameters {
		if parameter.In == "query" {
			kind, array := fieldKind(parameter.Schema, schemas)
			byName[parameter.Name] = field{Name: parameter.Name, Kind: kind, Array: array}
		}
	}
	body := deref(op.RequestBody.Content["application/json"].Schema, schemas)
	if properties, ok := body["properties"].(map[string]any); ok {
		for name, raw := range properties {
			if node, ok := raw.(map[string]any); ok {
				kind, array := fieldKind(node, schemas)
				byName[name] = field{Name: name, Kind: kind, Array: array}
			}
		}
	}
	fields := make([]field, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		fields = append(fields, byName[name])
	}
	return fields
}

// deref follows $ref to component schemas until the node is not a reference.
func deref(node map[string]any, schemas map[string]map[string]any) map[string]any {
	for range len(schemas) + 1 {
		ref, ok := node["$ref"].(string)
		if !ok || !strings.HasPrefix(ref, componentPrefix) {
			return node
		}
		node = schemas[strings.TrimPrefix(ref, componentPrefix)]
	}
	return node
}

// fieldKind is how a query value for a field of this schema is converted, read through references
// and through a null alternative, as the TypeScript reads through optional, default, nullable and
// readonly wrappers.
func fieldKind(node map[string]any, schemas map[string]map[string]any) (string, bool) {
	node = deref(node, schemas)
	for _, key := range []string{"anyOf", "oneOf"} {
		variants, ok := node[key].([]any)
		if !ok {
			continue
		}
		var real []map[string]any
		for _, raw := range variants {
			variant, ok := raw.(map[string]any)
			if ok && deref(variant, schemas)["type"] != "null" {
				real = append(real, variant)
			}
		}
		if len(real) == 1 {
			return fieldKind(real[0], schemas)
		}
		return "text", false
	}
	switch jsonType(node["type"]) {
	case "integer", "number":
		return "number", false
	case "boolean":
		return "boolean", false
	case "array":
		if items, ok := node["items"].(map[string]any); ok {
			kind, _ := fieldKind(items, schemas)
			return kind, true
		}
		return "text", true
	}
	return "text", false
}

// jsonType is a schema's type: the string, or the one entry of a type list that is not "null".
func jsonType(raw any) string {
	switch value := raw.(type) {
	case string:
		return value
	case []any:
		found := ""
		for _, item := range value {
			if text, ok := item.(string); ok && text != "null" {
				if found != "" {
					return ""
				}
				found = text
			}
		}
		return found
	}
	return ""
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
	fmt.Fprintf(&out, "package %s\n\n", Package)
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
