package cli

import (
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// help_header is the first line of orch help output.
const help_header = "orch - the single controller for coding agents, in any plexer."
const helpPointer = "'orch help <command>' (or 'orch <command> -h') prints usage, doctrine, and every flag."
const helpFooter = "Target: agent name, identity key, or unique handle suffix. Tabs resolve by id or unique label."

// sectionTitle is the title shown above a help section's rows.
func sectionTitle(section orchd.HelpSection) string {
	switch section {
	case orchd.HelpSectionObserve:
		return "OBSERVE"
	case orchd.HelpSectionDispatch:
		return "DISPATCH"
	case orchd.HelpSectionCollect:
		return "COLLECT"
	case orchd.HelpSectionQueue:
		return "QUEUE"
	case orchd.HelpSectionReview:
		return "REVIEW"
	case orchd.HelpSectionAgents:
		return "AGENTS (never steals focus except 'focus')"
	case orchd.HelpSectionTabs:
		return "TABS AND SPACES"
	case orchd.HelpSectionMaintenance:
		return "MAINTENANCE"
	}
	return string(section)
}

// MapSynopsis renders a command for the orch help map.
func MapSynopsis(spec orchd.CommandSpec) string {
	line := Synopsis(spec, []string{spec.Name})
	if len(UnnamedFlags(spec)) > 0 {
		return line + " [flags]"
	}
	return line
}
func textLength(value string) int { return len(utf16.Encode([]rune(value))) }
func mapLine(spec orchd.CommandSpec) string {
	usage := "  " + MapSynopsis(spec)
	if textLength(usage) < 48 {
		return usage + strings.Repeat(" ", 48-textLength(usage)) + spec.Summary + "\n"
	}
	return usage + "\n" + strings.Repeat(" ", 48) + spec.Summary + "\n"
}
func mapSection(section orchd.HelpSection, commands []orchd.CommandSpec) string {
	var rows strings.Builder
	for _, spec := range commands {
		if spec.Section != nil && *spec.Section == section {
			rows.WriteString(mapLine(spec))
		}
	}
	return sectionTitle(section) + "\n" + rows.String() + "\n"
}

// RenderMap renders every top-level command under its section.
func RenderMap(commands []orchd.CommandSpec) string {
	var sections strings.Builder
	for _, section := range orchd.HelpSectionValues {
		sections.WriteString(mapSection(section, commands))
	}
	return help_header + "\n" + helpPointer + "\n\n" + sections.String() + helpFooter + "\n"
}
func flagSpellings(flag orchd.FlagSpec) string {
	aliases := []string{}
	if flag.Aliases != nil {
		aliases = *flag.Aliases
	}
	short, long := []string{}, []string{}
	for _, alias := range aliases {
		if strings.HasPrefix(alias, "--") {
			long = append(long, alias)
		} else {
			short = append(short, alias)
		}
	}
	names := append(short, flag.Name)
	names = append(names, long...)
	result := strings.Join(names, ", ")
	if flag.Arity == orchd.FlagArity("none") {
		return result
	}
	repeat := ""
	if flag.Arity == orchd.FlagArity("many") {
		repeat = "..."
	}
	return result + " " + ptr(flag.Placeholder) + repeat
}
func flagRow(flag orchd.FlagSpec, indent string) string {
	spellings := indent + flagSpellings(flag)
	if textLength(spellings) < 28 {
		return spellings + strings.Repeat(" ", 28-textLength(spellings)) + flag.Help + "\n"
	}
	return spellings + "\n" + strings.Repeat(" ", 28) + flag.Help + "\n"
}
func flagRows(flags []orchd.FlagSpec, indent string) string {
	var rows strings.Builder
	for _, flag := range flags {
		rows.WriteString(flagRow(flag, indent))
	}
	return rows.String()
}
func flagTable(title string, flags []orchd.FlagSpec) string {
	if len(flags) == 0 {
		return ""
	}
	return title + "\n" + flagRows(flags, "  ")
}
func subcommandBlock(child orchd.CommandSpec, parentPath []string, indent string) string {
	path := append(append([]string{}, parentPath...), child.Name)
	nested := ""
	if child.Subcommands != nil {
		for _, grandchild := range *child.Subcommands {
			nested += subcommandBlock(grandchild, path, indent+"  ")
		}
	}
	flags := []orchd.FlagSpec{}
	if child.Flags != nil {
		flags = child.Flags
	}
	return indent + UsageLine(child, path) + "\n" + indent + "    " + child.Summary + "\n" + flagRows(flags, indent+"    ") + nested
}
func docBlock(doc helpDoc) string {
	if doc.Text != nil {
		return *doc.Text + "\n"
	}
	return "(no doctrine: " + ptr(doc.Missing) + " is missing; 'orch doctor' reports it)\n"
}
func subcommandTable(spec orchd.CommandSpec) string {
	if spec.Subcommands == nil || len(*spec.Subcommands) == 0 {
		return ""
	}
	var rows strings.Builder
	for _, child := range *spec.Subcommands {
		rows.WriteString(subcommandBlock(child, []string{spec.Name}, "  "))
		rows.WriteString("\n")
	}
	return "Subcommands:\n" + strings.TrimSuffix(rows.String(), "\n")
}

// RenderTopic renders one command's help, doctrine, flags, subcommands, and globals.
func RenderTopic(spec orchd.CommandSpec, doc helpDoc, globals []orchd.FlagSpec) string {
	flags := []orchd.FlagSpec{}
	if spec.Flags != nil {
		flags = spec.Flags
	}
	sections := []string{docBlock(doc), flagTable("Flags:", flags)}
	sections = append(sections, subcommandTable(spec), flagTable("Global:", globals))
	kept := sections[:0]
	for _, section := range sections {
		if section != "" {
			kept = append(kept, section)
		}
	}
	return UsageLine(spec, []string{spec.Name}) + "\n\n" + strings.Join(kept, "\n")
}
