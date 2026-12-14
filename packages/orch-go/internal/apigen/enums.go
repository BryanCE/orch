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

// enumsSource writes, for every string enum component of the document, a slice of its values. The
// components are in the order of their names. Each slice holds the values in the order the document
// declares them. A nullable enum and an enum with a value that is not a string are skipped, and so is
// every other component.
func enumsSource(data []byte) ([]byte, error) {
	var document struct {
		Components componentSchemas[schemaNode] `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("read components.schemas: %w", err)
	}
	schemas := document.Components.Schemas
	var body bytes.Buffer
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		values, ok := stringEnum(schemas[name])
		if !ok {
			continue
		}
		quoted := make([]string, len(values))
		for i, value := range values {
			quoted[i] = strconv.Quote(value)
		}
		fmt.Fprintf(&body, "// %sValues is every %s, in the order the protocol declares them.\n", name, name)
		fmt.Fprintf(&body, "var %sValues = []%s{%s}\n\n", name, name, strings.Join(quoted, ", "))
	}
	var out bytes.Buffer
	out.WriteString(header)
	fmt.Fprintf(&out, "package %s\n\n", Package)
	out.Write(body.Bytes())
	return format.Source(out.Bytes())
}

// stringEnum is the values of a node that is a string enum, in declaration order. A node is one when
// it has enum, its type is "string" or absent, and every entry of enum is a JSON string.
func stringEnum(node schemaNode) ([]string, bool) {
	if node.Enum == nil {
		return nil, false
	}
	if len(node.Type) > 0 {
		if text, ok := jsonString(node.Type); !ok || text != "string" {
			return nil, false
		}
	}
	values := make([]string, 0, len(node.Enum))
	for _, raw := range node.Enum {
		text, ok := jsonString(raw)
		if !ok {
			return nil, false
		}
		values = append(values, text)
	}
	return values, true
}
