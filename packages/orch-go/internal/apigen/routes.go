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

// route is one entry of x-orch-routes: an RPC method and the REST route that reaches it.
type route struct {
	Method   string `json:"method"`
	Verb     string `json:"verb"`
	Path     string `json:"path"`
	Tag      string `json:"tag"`
	Summary  string `json:"summary"`
	Internal bool   `json:"internal"`
	Stream   bool   `json:"stream"`
}

// field is one top-level field of a method's params: its name, and how a query value for it is
// converted. Kind is "number", "boolean" or "text"; Array marks a field that takes every value of a
// repeated query key.
type field struct {
	Name  string
	Kind  string
	Array bool
}

// operation is the part of an OpenAPI operation that declares a method's params.
type componentSchemas[T any] struct {
	Schemas map[string]T `json:"schemas"`
}

type operation struct {
	OperationID string `json:"operationId"`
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
}

// fieldsByMethod reads, for each operation of the document, the fields its params declare: its
// query parameters, then the top-level properties of its JSON body, each once, sorted by name.
func fieldsByMethod(data []byte) (map[string][]field, error) {
	var document struct {
		Paths      map[string]map[string]operation  `json:"paths"`
		Components componentSchemas[map[string]any] `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("read paths: %w", err)
	}
	schemas := document.Components.Schemas
	out := map[string][]field{}
	for _, verbs := range document.Paths {
		for _, op := range verbs {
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
			out[op.OperationID] = fields
		}
	}
	return out, nil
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

// routesSource declares every RPC method's name and its route, in the order of x-orch-routes, which
// is the order of the TypeScript route table. Two methods whose names give the same Go constant are
// an error.
func routesSource(data []byte) ([]byte, error) {
	var document struct {
		Routes []route `json:"x-orch-routes"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("read x-orch-routes: %w", err)
	}
	fields, err := fieldsByMethod(data)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString(header)
	fmt.Fprintf(&out, "package %s\n\n", Package)
	out.WriteString("// RPCMethod is the name of one RPC method.\ntype RPCMethod string\n\n")
	if len(document.Routes) > 0 {
		out.WriteString("const (\n")
		owner := map[string]string{}
		for _, r := range document.Routes {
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
	out.WriteString("// Routes is every method's route, in the order of the route table.\n")
	if len(document.Routes) == 0 {
		out.WriteString("var Routes = []Route{}\n")
		return format.Source(out.Bytes())
	}
	out.WriteString("var Routes = []Route{\n")
	for _, r := range document.Routes {
		fmt.Fprintf(&out, "\t{Method: %q, Verb: %q, Path: %q, Tag: %q, Summary: %q, Internal: %t, Stream: %t, Fields: []RouteField{", r.Method, r.Verb, r.Path, r.Tag, r.Summary, r.Internal, r.Stream)
		for i, f := range fields[r.Method] {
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
