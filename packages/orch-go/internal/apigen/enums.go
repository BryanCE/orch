package apigen

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// enumsSource writes, for every string enum component of the document, a slice of its values. The
// components are in the order of their names. Each slice holds the values in the order the document
// declares them. A nullable enum and an enum with a value that is not a string are skipped, and so is
// every other component.
func enumsSource(data []byte) ([]byte, error) {
	return componentsSource(data, nil, func(body *bytes.Buffer, name string, schemas map[string]schemaNode) error {
		values, ok := stringEnum(schemas[name])
		if !ok {
			return nil
		}
		quoted := make([]string, len(values))
		for i, value := range values {
			quoted[i] = strconv.Quote(value)
		}
		fmt.Fprintf(body, "// %sValues is every %s, in the order the protocol declares them.\n", name, name)
		fmt.Fprintf(body, "var %sValues = []%s{%s}\n\n", name, name, strings.Join(quoted, ", "))
		return nil
	})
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
