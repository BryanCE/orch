// Package protogen turns orch's RPC protocol, as packages/orch/protocol/rpc.schema.json states
// it, into Go types. The schema is written by packages/orch/scripts/protocol/export.ts from the
// zod tables in protocol.ts; this package reads only the JSON, never the TypeScript.
package protogen

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Schema is the part of JSON Schema the export emits. Properties keep their order so the
// generated structs read in the order protocol.ts declares their fields.
type Schema struct {
	Ref                  string
	Types                []string
	Const                json.RawMessage
	Enum                 []string
	Properties           Ordered
	Required             []string
	AdditionalProperties *Schema
	Items                *Schema
	PrefixItems          []*Schema
	AnyOf                []*Schema
	OneOf                []*Schema
	// Raw is the schema's own JSON, compacted: two schemas with the same Raw are one Go type.
	Raw string
}

type rawSchema struct {
	Ref                  string            `json:"$ref"`
	Type                 json.RawMessage   `json:"type"`
	Const                json.RawMessage   `json:"const"`
	Enum                 []json.RawMessage `json:"enum"`
	Properties           Ordered           `json:"properties"`
	Required             []string          `json:"required"`
	AdditionalProperties json.RawMessage   `json:"additionalProperties"`
	Items                *Schema           `json:"items"`
	PrefixItems          []*Schema         `json:"prefixItems"`
	AnyOf                []*Schema         `json:"anyOf"`
	OneOf                []*Schema         `json:"oneOf"`
}

// UnmarshalJSON reads one schema and keeps its compacted text.
func (s *Schema) UnmarshalJSON(data []byte) error {
	var raw rawSchema
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	types, err := typeList(raw.Type)
	if err != nil {
		return err
	}
	enum := make([]string, 0, len(raw.Enum))
	for _, value := range raw.Enum {
		var text string
		if err := json.Unmarshal(value, &text); err != nil {
			return fmt.Errorf("enum value %s is not a string", value)
		}
		enum = append(enum, text)
	}
	var additional *Schema
	if len(raw.AdditionalProperties) > 0 && raw.AdditionalProperties[0] == '{' {
		additional = new(Schema)
		if err := json.Unmarshal(raw.AdditionalProperties, additional); err != nil {
			return err
		}
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		return err
	}
	*s = Schema{
		Ref:                  raw.Ref,
		Types:                types,
		Const:                raw.Const,
		Enum:                 enum,
		Properties:           raw.Properties,
		Required:             raw.Required,
		AdditionalProperties: additional,
		Items:                raw.Items,
		PrefixItems:          raw.PrefixItems,
		AnyOf:                raw.AnyOf,
		OneOf:                raw.OneOf,
		Raw:                  compact.String(),
	}
	return nil
}

// typeList reads `type`, which is one name or a list of names.
func typeList(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if raw[0] == '"' {
		var one string
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, err
		}
		return []string{one}, nil
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err != nil {
		return nil, err
	}
	return many, nil
}

// Entry is one named schema in an ordered object.
type Entry struct {
	Name   string
	Schema *Schema
}

// Ordered is a JSON object of schemas, in the order it was written.
type Ordered []Entry

// UnmarshalJSON reads the object key by key so the order survives.
func (o *Ordered) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	open, err := decoder.Token()
	if err != nil {
		return err
	}
	if open != json.Delim('{') {
		return fmt.Errorf("expected an object, got %v", open)
	}
	entries := Ordered{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok {
			return fmt.Errorf("object key %v is not a string", key)
		}
		schema := new(Schema)
		if err := decoder.Decode(schema); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		entries = append(entries, Entry{Name: name, Schema: schema})
	}
	if _, err := decoder.Token(); err != nil {
		return err
	}
	*o = entries
	return nil
}

// Lookup returns the schema under name, or nil.
func (o Ordered) Lookup(name string) *Schema {
	for _, entry := range o {
		if entry.Name == name {
			return entry.Schema
		}
	}
	return nil
}

// Document is rpc.schema.json as a whole.
type Document struct {
	Constants map[string]map[string]string `json:"constants"`
	Methods   Ordered                      `json:"methods"`
	Lines     Ordered                      `json:"lines"`
	Defs      Ordered                      `json:"$defs"`
}

// isRequired says whether name is in the schema's required list.
func (s *Schema) isRequired(name string) bool {
	for _, required := range s.Required {
		if required == name {
			return true
		}
	}
	return false
}

// constString is the schema's const when it is a string.
func (s *Schema) constString() (string, bool) {
	if len(s.Const) == 0 || s.Const[0] != '"' {
		return "", false
	}
	var value string
	if err := json.Unmarshal(s.Const, &value); err != nil {
		return "", false
	}
	return value, true
}

// isNull says whether the schema admits only null.
func (s *Schema) isNull() bool {
	return len(s.Types) == 1 && s.Types[0] == "null"
}
