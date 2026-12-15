package apigen

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// settingsValuesFile is the generated file that declares the settings as orch reads them.
const settingsValuesFile = "settings-values.gen.go"

// isValueInitialism reports whether word, a word of a settings key, is one Go writes in capitals beside
// the ones in initialisms: ms is MS, mb is MB, mcp is MCP and acp is ACP.
func isValueInitialism(word string) bool {
	switch word {
	case "ms", "mb", "mcp", "acp":
		return true
	}
	return false
}

// valueStructNameOf is the Go name of the section struct a section's key or `$ref` names, when that name
// is not "OrchSettings" and the section's name in Pascal case. The rule does not reach these: these types
// were named before the generator and every caller uses the name.
func valueStructNameOf(id string) (string, bool) {
	switch id {
	case "notification":
		return "NotificationSettings", true
	case "grants":
		return "GrantSettings", true
	case "update":
		return "UpdateSettings", true
	case "CommandRule":
		return "OrchSettingsCommandPolicy", true
	}
	return "", false
}

// valueTypeOf is the Go type of a key whose type the schema cannot state, by `<section>.<key>`, or by the
// key alone for a section. A `$ref` section is named by the schema it refers to. A section listed here has
// no struct of its own: its type is declared by hand. The schema knows a string, an integer, a list and a
// map, never the named Go type of a string that is one of a set, the pointer the hand type keeps for a key
// that may be left unset, or a type declared outside the settings.
func valueTypeOf(key string) (string, bool) {
	switch key {
	case "runtime":
		return "orchd.OrchRuntime", true
	case "notify":
		return "[]NotifyEntry", true
	case "hosts":
		return "map[string]HostSettings", true
	case "worktrees":
		return "WorktreeConfig", true
	case "enabled.adapters":
		return "[]AdapterId", true
	case "enabled.backends":
		return "[]BackendId", true
	case "defaults.adapter":
		return "*AdapterId", true
	case "defaults.backend":
		return "*BackendId", true
	case "defaults.models":
		return "map[AdapterId]string", true
	case "defaults.thinking":
		return "ThinkingLevel", true
	case "defaults.thinking_by_harness":
		return "map[AdapterId]ThinkingLevel", true
	case "defaults.forms":
		return "map[AdapterId]FormId", true
	case "defaults.extensions":
		return "map[AdapterId]string", true
	case "mail.to_spawner", "mail.to_worker", "mail.to_orch":
		return "MailDelivery", true
	case "models.allowed", "models.preferred", "council.models":
		return "map[AdapterId][]string", true
	case "workers.compact_at_tokens":
		return "CompactionTable", true
	case "retention.ended_agents_days":
		return "*float64", true
	case "retention.sweep_interval_ms":
		return "*int64", true
	case "monitor.on":
		return "[]orchd.AgentState", true
	case "logging.level":
		return "LogLevel", true
	case "notification.position":
		return "NotificationPosition", true
	case "CommandRule.applies_to":
		return "[]Role", true
	case "update.channel":
		return "UpdateChannel", true
	case "tiling.first_split":
		return "TileFirstSplit", true
	case "council.stop":
		return "CouncilStopMode", true
	case "council.context":
		return "CouncilContext", true
	}
	return "", false
}

// valueName is the Go field name of a settings key: each word of the snake case key in Pascal
// case, an initialism in capitals. request_timeout_ms is RequestTimeoutMS and ssh_command is SSHCommand.
func valueName(key string) string {
	var out strings.Builder
	for _, word := range strings.Split(key, "_") {
		if isValueInitialism(word) {
			out.WriteString(strings.ToUpper(word))
			continue
		}
		out.WriteString(exported(word))
	}
	return out.String()
}

// SettingsValues returns the generated file of package types that declares the settings as orch
// reads them: OrchSettings, one struct per section, GlobalSettings and its fleet. Its sources are
// the "global" and "project" schemas in packages/orch/protocol/settings-schema.json and the
// x-orch-settings-defaults of the OpenAPI document at specPath.
//
//   - A key with a default is a plain value. A key without one is a pointer when it is a scalar,
//     and a slice or a map, nil when no file sets it, otherwise. A key that may be null is a pointer.
//   - A pointer that cannot be null carries omitempty.
//   - A section is a struct named OrchSettings and the section's name, and a field is named by valueName.
//   - GlobalSettings holds each section of the global schema the project schema lacks. A section the
//     project schema keeps with fewer keys is a GlobalSettings struct of the keys it lacks.
//   - A type the schema cannot state is in valueTypeOf, and a name the rule does not give is in valueStructNameOf.
func SettingsValues(schemaPath, specPath string) (map[string][]byte, error) {
	document, err := readDocument(schemaPath)
	if err != nil {
		return nil, err
	}
	global, project := document.Get("global"), document.Get("project")
	if global.Get("properties") == nil || project.Get("properties") == nil {
		return nil, fmt.Errorf("%s: the global and project schemas are not objects with properties", schemaPath)
	}
	data, err := os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}
	var extension extensions
	if err := json.Unmarshal(data, &extension); err != nil {
		return nil, fmt.Errorf("read the x-orch extensions of %s: %w", specPath, err)
	}
	var defaults map[string]json.RawMessage
	if err := json.Unmarshal(extension.SettingsDefaults, &defaults); err != nil {
		return nil, fmt.Errorf("read x-orch-settings-defaults of %s: %w", specPath, err)
	}
	values := &valueGen{global: global, project: project, defaults: defaults, declared: map[string]bool{}, sections: map[string]string{}}
	values.types = newShapes(shapeRules{
		comment:   "",
		optional:  func(*schema.Value, string) bool { return false },
		nullable:  func(inner string) string { return "*" + inner },
		reference: referenceIn(global, func(name string) string { return name }),
	})
	values.orchSettings()
	values.globalSettings()
	if values.types.err != nil {
		return nil, fmt.Errorf("%s: %w", schemaPath, values.types.err)
	}
	return generatedSettingsFile(settingsValuesHeader, values.declarations, "format the settings value types", settingsValuesFile)
}

// settingsValuesHeader opens the generated file.
const settingsValuesHeader = `// Code generated by cmd/apigen from the settings file schemas and SETTINGS_DEFAULTS. DO NOT EDIT.

package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

`

// valueGen collects the declarations of the value family, in the order they are first met.
type valueGen struct {
	global       *schema.Value
	project      *schema.Value
	defaults     map[string]json.RawMessage
	types        *shapes
	declarations []string
	declared     map[string]bool
	// sections is the Go type already made for a section, by the section's key.
	sections map[string]string
}

// reserve takes the next place in the declarations, so a struct comes before the structs it holds.
func (g *valueGen) reserve() int {
	g.declarations = append(g.declarations, "")
	return len(g.declarations) - 1
}

// orchSettings declares OrchSettings and, through each field, every section struct.
func (g *valueGen) orchSettings() {
	slot := g.reserve()
	var out strings.Builder
	out.WriteString("// OrchSettings is the settings as orch reads them: a key with a default holds its value, and a key without\n")
	out.WriteString("// one is a pointer, a slice or a map that is nil when no settings file sets it.\n")
	out.WriteString("type OrchSettings struct {\n")
	properties := g.global.Get("properties")
	for _, key := range properties.Keys {
		property := properties.Fields[key]
		if property.Get("const") != nil {
			continue
		}
		if description := property.Text("description"); description != "" {
			fmt.Fprintf(&out, "\t// %s\n", oneLine(description))
		}
		fmt.Fprintf(&out, "\t%s %s `json:\"%s\"`\n", valueName(key), g.section(key, property), key)
	}
	out.WriteString("}\n")
	g.declarations[slot] = out.String()
}

// globalSettings declares GlobalSettings: the sections only the global file holds. A section the
// project file keeps with fewer keys becomes a struct of the keys the project file lacks.
func (g *valueGen) globalSettings() {
	slot := g.reserve()
	var out strings.Builder
	out.WriteString("// GlobalSettings is the part of OrchSettings only the global settings file holds: the sections the\n")
	out.WriteString("// project file lacks, and of a section the project file keeps in part, the keys it lacks.\n")
	out.WriteString("type GlobalSettings struct {\n")
	properties := g.global.Get("properties")
	kept := g.project.Get("properties")
	for _, key := range properties.Keys {
		property := properties.Fields[key]
		if property.Get("const") != nil {
			continue
		}
		goType := ""
		if projectSection := kept.Get(key); projectSection == nil {
			goType = g.section(key, property)
		} else if lacking := lackingKeys(property, projectSection); len(lacking) > 0 {
			goType = g.structOf("GlobalSettings"+valueName(key), key, key, property, func(each string) bool { return lacking[each] })
		} else {
			continue
		}
		fmt.Fprintf(&out, "\t%s %s `json:\"%s\"`\n", valueName(key), goType, key)
	}
	out.WriteString("}\n")
	g.declarations[slot] = out.String()
}

// lackingKeys is the keys of a section's properties that the project file's section does not have.
func lackingKeys(global, project *schema.Value) map[string]bool {
	kept := map[string]bool{}
	if properties := project.Get("properties"); properties != nil {
		for _, key := range properties.Keys {
			kept[key] = true
		}
	}
	lacking := map[string]bool{}
	if properties := global.Get("properties"); properties != nil {
		for _, key := range properties.Keys {
			if !kept[key] {
				lacking[key] = true
			}
		}
	}
	return lacking
}

// section is the Go type of one top-level key. A section with properties is a struct; any other key
// is the type of its value.
func (g *valueGen) section(key string, property *schema.Value) string {
	if made, ok := g.sections[key]; ok {
		return made
	}
	made := g.sectionType(key, property)
	g.sections[key] = made
	return made
}

func (g *valueGen) sectionType(key string, property *schema.Value) string {
	if goType, ok := valueTypeOf(key); ok {
		return goType
	}
	node, id := property, key
	if name, ok := referenceName(property); ok {
		node, id = g.global.Get("$defs").Get(name), name
		if node == nil {
			g.types.fail(fmt.Sprintf("%s names no schema", property.Text("$ref")))
			return "json.RawMessage"
		}
	}
	if properties := node.Get("properties"); properties != nil && len(properties.Keys) > 0 {
		name, ok := valueStructNameOf(id)
		if !ok {
			name = "OrchSettings" + valueName(key)
		}
		if g.declared[name] {
			return name
		}
		return g.structOf(name, id, key, node, keepAll)
	}
	return g.types.typeOf("OrchSettings"+valueName(key), property)
}

// keepAll keeps every property of a struct.
func keepAll(string) bool { return true }

// structOf declares node as a struct called name, from its properties that keep accepts, and returns
// the name. id is the key of the section, or the name of the schema a section refers to, that
// valueTypeOf is keyed by. section is the key of the section whose defaults the struct holds.
func (g *valueGen) structOf(name, id, section string, node *schema.Value, keep func(string) bool) string {
	if g.declared[name] {
		g.types.fail(fmt.Sprintf("two shapes are both named %s", name))
		return name
	}
	g.declared[name] = true
	slot := g.reserve()
	defaulted := g.defaulted(section)
	var out strings.Builder
	fmt.Fprintf(&out, "// %s is the %s settings with every default filled.\n", name, section)
	if description := node.Text("description"); description != "" {
		fmt.Fprintf(&out, "// %s\n", oneLine(description))
	}
	fmt.Fprintf(&out, "type %s struct {\n", name)
	properties := node.Get("properties")
	for _, key := range properties.Keys {
		if !keep(key) {
			continue
		}
		property := properties.Fields[key]
		goType, nullable := g.fieldType(name, id, key, property, defaulted[key])
		tag := key
		if strings.HasPrefix(goType, "*") && !nullable {
			tag += ",omitempty"
		}
		if description := property.Text("description"); description != "" {
			fmt.Fprintf(&out, "\t// %s\n", oneLine(description))
		}
		fmt.Fprintf(&out, "\t%s %s `json:\"%s\"`\n", valueName(key), goType, tag)
	}
	out.WriteString("}\n")
	g.declarations[slot] = out.String()
	return name
}

// fieldType is the Go type of one key of a section, and whether the schema lets its value be null.
func (g *valueGen) fieldType(structName, id, key string, property *schema.Value, hasDefault bool) (string, bool) {
	_, nullable := nullableOf(property)
	if goType, ok := valueTypeOf(id + "." + key); ok {
		return goType, nullable
	}
	goType := g.types.typeOf(structName+valueName(key), property)
	if !hasDefault && !nullable {
		goType = absentAsNil(goType)
	}
	return goType, nullable
}

// defaulted is the keys the defaults give a value for the section. A default that is not an object,
// such as a list, has no keys of its own.
func (g *valueGen) defaulted(section string) map[string]bool {
	keys := map[string]bool{}
	var values map[string]json.RawMessage
	if json.Unmarshal(g.defaults[section], &values) != nil {
		return keys
	}
	for key := range values {
		keys[key] = true
	}
	return keys
}
