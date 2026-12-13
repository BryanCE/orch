package apigen

import (
	"strings"
	"testing"
)

const settingsTypesFixture = `{
  "install": {
    "$defs": {
      "CommandRule": {"type": "object", "description": "Commands covered by a rule.", "properties": {"commands": {"type": "array", "items": {"type": "string"}}}, "additionalProperties": false},
      "Role": {"type": "string", "enum": ["orch", "worker"]}
    },
    "type": "object",
    "properties": {
      "schemaVersion": {"type": "number", "const": 1},
      "fleet": {"type": "object", "description": "Fleet\n limits.", "properties": {
        "max_depth": {"type": "integer", "description": "How deep a spawn tree may go."},
        "role": {"$ref": "#/$defs/Role"}
      }, "additionalProperties": false},
      "retention": {"type": "object", "properties": {"ended_agents_days": {"anyOf": [{"type": "integer"}, {"type": "null"}]}}},
      "locked_commands": {"$ref": "#/$defs/CommandRule"},
      "denied_commands": {"$ref": "#/$defs/CommandRule"},
      "models": {"type": "object", "propertyNames": {"type": "string"}, "additionalProperties": {"type": "array", "items": {"type": "string"}}},
      "notify": {"type": "array", "items": {"oneOf": [{"type": "object", "properties": {"sink": {"const": "bell"}}}, {"type": "object", "properties": {"sink": {"const": "command"}}}]}},
      "env": {"type": "object", "additionalProperties": {"type": "string"}},
      "enabled": {"type": "boolean"}
    },
    "additionalProperties": false
  },
  "project": {"type": "object"}
}`

func TestSettingsTypesDeclareTheFile(t *testing.T) {
	files, err := SettingsTypes(writeSettingsSchema(t, settingsTypesFixture))
	if err != nil {
		t.Fatal(err)
	}
	source := string(files["settings-file.gen.go"])
	for _, want := range []string{
		"package types",
		"type SettingsFile struct {",
		"SchemaVersion *float64 `json:\"schemaVersion,omitempty\"`",
		"Fleet *SettingsFileFleet `json:\"fleet,omitempty\"`",
		"// Fleet limits.",
		"// How deep a spawn tree may go.",
		"MaxDepth *int64 `json:\"max_depth,omitempty\"`",
		"Role *string `json:\"role,omitempty\"`",
		"EndedAgentsDays *Null[int64] `json:\"ended_agents_days,omitempty\"`",
		"LockedCommands *SettingsFileCommandRule `json:\"locked_commands,omitempty\"`",
		"DeniedCommands *SettingsFileCommandRule `json:\"denied_commands,omitempty\"`",
		"type SettingsFileCommandRule struct {",
		"Commands []string `json:\"commands,omitempty\"`",
		"Models map[string][]string `json:\"models,omitempty\"`",
		"Notify []json.RawMessage `json:\"notify,omitempty\"`",
		"Env map[string]string `json:\"env,omitempty\"`",
		"Enabled *bool `json:\"enabled,omitempty\"`",
	} {
		if !strings.Contains(squeezed(source), want) {
			t.Errorf("the generated file lacks %q", want)
		}
	}
	if count := strings.Count(source, "type SettingsFileCommandRule struct"); count != 1 {
		t.Errorf("SettingsFileCommandRule is declared %d times", count)
	}
	if file, fleet := strings.Index(source, "type SettingsFile struct"), strings.Index(source, "type SettingsFileFleet struct"); file > fleet {
		t.Error("the file's own struct comes after a struct it holds")
	}
}

func TestSettingsTypesRejectASchemaThatIsNotAnObject(t *testing.T) {
	_, err := SettingsTypes(writeSettingsSchema(t, `{"install": {"type": "string"}, "project": {}}`))
	if err == nil || !strings.Contains(err.Error(), "not an object with properties") {
		t.Fatalf("error: %v", err)
	}
}

func TestSettingsTypesRejectAReferenceToNothing(t *testing.T) {
	_, err := SettingsTypes(writeSettingsSchema(t, `{"install": {"type": "object", "properties": {"a": {"$ref": "#/$defs/Missing"}}}, "project": {}}`))
	if err == nil || !strings.Contains(err.Error(), "names no schema") {
		t.Fatalf("error: %v", err)
	}
}

// squeezed is source with each run of spaces and tabs as one space, so a test line matches a field
// whatever column gofmt aligned it to.
func squeezed(source string) string {
	lines := strings.Split(source, "\n")
	for index, line := range lines {
		lines[index] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n")
}
