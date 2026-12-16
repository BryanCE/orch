package apigen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"slices"
)

// componentPrefix is the $ref prefix of a component schema.
const componentPrefix = "#/components/schemas/"

// schemaNode is the part of a JSON Schema node that the tagged unions read.
type schemaNode struct {
	Ref           string                `json:"$ref"`
	Type          json.RawMessage       `json:"type"`
	Const         json.RawMessage       `json:"const"`
	Enum          []json.RawMessage     `json:"enum"`
	Required      []string              `json:"required"`
	Properties    map[string]schemaNode `json:"properties"`
	OneOf         []schemaNode          `json:"oneOf"`
	AnyOf         []schemaNode          `json:"anyOf"`
	Discriminator *discriminator        `json:"discriminator"`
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
	fmt.Fprintf(&out, "package %s\n\n", packageName)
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
