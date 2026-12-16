package settings

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	BrowseKeybar = "up/down move | enter edit | ctrl+d clear value | a agent may write | / search | esc quit"
	SearchKeybar = "type to narrow | up/down move | enter keep matches | esc clear"
	SelectKeybar = "up/down choose | enter save | esc cancel"
	MultiKeybar  = "up/down move | space toggle | enter save | esc cancel"
	SinksKeybar  = "up/down move | space toggle | e edit value | w when it fires | enter save | esc cancel"
	InputKeybar  = "enter save | ctrl+u clear | esc cancel"
)

type ViewSource struct {
	Kind      string             `json:"kind"`
	Overrides types.SettingValue `json:"overrides,omitempty"`
}
type ViewSpec struct {
	Key   string            `json:"key"`
	Group string            `json:"group"`
	Help  string            `json:"help"`
	Type  types.SettingKind `json:"type"`
	Write bool              `json:"write,omitempty"`
}
type ViewEntry struct {
	Spec          ViewSpec           `json:"spec"`
	Value         types.SettingValue `json:"value"`
	Source        ViewSource         `json:"source"`
	AgentWritable bool               `json:"agentWritable"`
}

// UnmarshalJSON reads the row's value and the value it overrides as the row's kind holds them.
func (e *ViewEntry) UnmarshalJSON(data []byte) error {
	spec, value, source, writable, err := types.DecodeRow(data, func(spec ViewSpec) types.SettingKindName { return spec.Type.Kind })
	if err != nil {
		return err
	}
	*e = ViewEntry{Spec: spec, Value: value, Source: ViewSource{Kind: source.Kind, Overrides: source.Overrides}, AgentWritable: writable}
	return nil
}

type SettingsScreen struct {
	Files struct {
		Local  orchd.Optional[string] `json:"local"`
		Global string                 `json:"global"`
	} `json:"files"`
	Editing      string                 `json:"editing"`
	Entries      []ViewEntry            `json:"entries"`
	FocusedIndex int                    `json:"focusedIndex"`
	Filter       string                 `json:"filter"`
	Searching    bool                   `json:"searching"`
	Status       orchd.Optional[string] `json:"status"`
}
type ViewDefect struct {
	Path       string                 `json:"path"`
	Value      *schema.Value          `json:"value,omitempty"`
	Problem    string                 `json:"problem"`
	Suggestion orchd.Optional[string] `json:"suggestion,omitzero"`
	Expected   *schema.Value          `json:"expected,omitempty"`
}
type RepairScreen struct {
	File         string                 `json:"file"`
	Defects      []ViewDefect           `json:"defects"`
	Choices      []types.RepairChoice   `json:"choices"`
	FocusedIndex int                    `json:"focusedIndex"`
	Status       orchd.Optional[string] `json:"status"`
}

const esc = "\x1b"

func ansi(code, text string) string { return esc + "[" + code + "m" + text + esc + "[22m" }
func bold(text string) string       { return ansi("1", text) }
func inverse(text string) string    { return esc + "[7m" + text + esc + "[27m" }
func yellow(text string) string     { return esc + "[33m" + text + esc + "[39m" }
func cyan(text string) string       { return esc + "[36m" + text + esc + "[39m" }
func red(text string) string        { return esc + "[31m" + text + esc + "[39m" }
func dim(text string) string        { return esc + "[2m" + text + esc + "[22m" }

var sgrPattern = regexp.MustCompile("\\x1b\\[[0-9;]*m")

// stripAnsi drops SGR styling so tests and width math can reason about the plain text.
func stripAnsi(text string) string { return sgrPattern.ReplaceAllString(text, "") }
func fitView(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if len([]rune(text)) <= width {
		return text
	}
	if width < 3 {
		return strings.Repeat(".", width)
	}
	r := []rune(text)
	return string(r[:width-3]) + "..."
}

// VisibleEntryIndices returns indices into entries that survive the filter, in display order.
func VisibleEntryIndices(entries []ViewEntry, filter string) []int {
	out := []int{}
	needle := strings.ToLower(filter)
	for i, e := range entries {
		value := DisplaySetting(e.Value, e.Spec.Type)
		if filter == "" || strings.Contains(strings.ToLower(e.Spec.Key), needle) || strings.Contains(strings.ToLower(e.Spec.Group), needle) || strings.Contains(strings.ToLower(e.Spec.Help), needle) || strings.Contains(strings.ToLower(value), needle) {
			out = append(out, i)
		}
	}
	return out
}

// windowBounds returns the window of total lines that keeps focus visible inside budget rows.
func windowBounds(total, focus, budget int) (int, int) {
	if total <= budget {
		return 0, total
	}
	half := budget / 2
	start := focus - half
	if start < 0 {
		start = 0
	}
	if start > total-budget {
		start = total - budget
	}
	return start, start + budget
}
func notedChoices(choices []string, notes map[string]string) []string {
	width := 0
	for _, c := range choices {
		if len([]rune(c)) > width {
			width = len([]rune(c))
		}
	}
	out := make([]string, len(choices))
	for i, c := range choices {
		note := notes[c]
		if note == "" {
			out[i] = c
		} else {
			out[i] = c + strings.Repeat(" ", width-len([]rune(c))) + "  " + note
		}
	}
	return out
}

// SelectOverlay draws the option list with the cursor row highlighted.
func SelectOverlay(choices []string, cursor int, notes map[string]string) []string {
	texts := notedChoices(choices, notes)
	out := make([]string, len(choices))
	for i, text := range texts {
		if i == cursor {
			out[i] = inverse(" > (*) " + text)
		} else {
			out[i] = "   ( ) " + text
		}
	}
	return out
}

// MultiOverlay draws checkboxes with the cursor row highlighted.
func MultiOverlay(choices []string, cursor int, selected []string, notes map[string]string) []string {
	texts := notedChoices(choices, notes)
	out := make([]string, len(choices))
	for i, c := range choices {
		box := "[ ]"
		for _, s := range selected {
			if c == s {
				box = "[x]"
			}
		}
		text := texts[i]
		if i == cursor {
			out[i] = inverse(" > " + box + " " + text)
		} else {
			out[i] = "   " + box + " " + text
		}
	}
	return out
}

// InputCursor draws the input line's cursor in inverse video.
func InputCursor(text string, cursor int) string {
	r := []rune(text)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(r) {
		cursor = len(r)
	}
	under := " "
	if cursor < len(r) {
		under = string(r[cursor])
	}
	return string(r[:cursor]) + inverse(under) + string(r[min(cursor+1, len(r)):])
}

// InputOverlay builds a text/integer/list edit line, example, and validation error.
func InputOverlay(key, input string, err, example orchd.Optional[string]) []string {
	lines := []string{" " + key + " = " + input}
	if example.Set && example.Value != "" {
		lines = append(lines, dim(" for example: "+example.Value))
	}
	if err.Set && err.Value != "" {
		lines = append(lines, yellow(" "+err.Value))
	}
	return lines
}
func repairActionLabel(defect ViewDefect, choice types.RepairChoice) string {
	switch choice {
	case types.RepairChoiceRename:
		s := ""
		if defect.Suggestion.Set {
			s = defect.Suggestion.Value
		}
		return "rename → " + s
	case types.RepairChoiceSet:
		return "set " + DisplayTree(defect.Expected)
	case types.RepairChoiceDrop:
		return "drop"
	case types.RepairChoiceLeave:
	}
	return "leave"
}

func visibleWindow(lines []string, focus, budget int) []string {
	start, end := windowBounds(len(lines), focus, budget)
	result := append([]string{}, lines[start:end]...)
	if start > 0 && len(result) > 0 {
		result[0] = dim(fmt.Sprintf(" ^ %d more", start))
	}
	if end < len(lines) && len(result) > 0 {
		result[len(result)-1] = dim(fmt.Sprintf(" v %d more", len(lines)-end))
	}
	return result
}
func sourceTag(e ViewEntry) string {
	tags := []string{}
	if !e.Spec.Write {
		tags = append(tags, "[read-only]")
	} else if e.Source.Kind == "project" {
		tags = append(tags, "[local over global]")
	} else if e.Source.Kind == "orchd" {
		tags = append(tags, "[orchd]")
	} else {
		label := e.Source.Kind
		if label == "global" {
			label = "global"
		}
		if label == "default" {
			label = "default"
		}
		tags = append(tags, "["+label+"]")
	}
	if e.AgentWritable {
		tags = append(tags, "[agent]")
	}
	return strings.Join(tags, " ")
}
func listLines(screen SettingsScreen, visible []int, columns int) ([]string, int) {
	keyWidth := 0
	for _, i := range visible {
		if i < len(screen.Entries) && len([]rune(screen.Entries[i].Spec.Key)) > keyWidth {
			keyWidth = len([]rune(screen.Entries[i].Spec.Key))
		}
	}
	lines := []string{}
	focus := 0
	group := ""
	for _, i := range visible {
		if i >= len(screen.Entries) {
			continue
		}
		e := screen.Entries[i]
		if e.Spec.Group != group {
			group = e.Spec.Group
			lines = append(lines, cyan(bold(" "+group)))
		}
		focused := i == screen.FocusedIndex
		tag := sourceTag(e)
		vw := columns - 3 - keyWidth - 2
		if tag != "" {
			vw -= len([]rune(tag)) + 2
		}
		value := fitView(DisplaySetting(e.Value, e.Spec.Type), vw)
		plain := fmt.Sprintf("%s%-*s  %s", map[bool]string{true: " > ", false: "   "}[focused], keyWidth, e.Spec.Key, value)
		if tag != "" {
			plain += "  " + tag
		}
		if focused {
			focus = len(lines)
			lines = append(lines, inverse(fitView(plain, columns-1)))
		} else {
			base := plain
			if tag != "" {
				base = plain[:len(plain)-len(tag)]
			}
			lines = append(lines, fitView(base, columns-1-len([]rune(tag)))+func() string {
				if tag != "" {
					return dim(tag)
				}
				return ""
			}())
		}
	}
	return lines, focus
}

// repairLine draws one defect: its padded path, value and problem, and the tag of the repair chosen.
func repairLine(d ViewDefect, choice types.RepairChoice, focused bool, pathWidth, columns int) string {
	path := d.Path
	if path == "" {
		path = "(whole file)"
	}
	path += strings.Repeat(" ", max(0, pathWidth-len([]rune(path))))
	value := ""
	if d.Value != nil {
		value = "= " + DisplayTree(d.Value)
	}
	text := fmt.Sprintf("%s%s  %s  %s", map[bool]string{true: " > ", false: "   "}[focused], path, value, d.Problem)
	tag := "[" + repairActionLabel(d, choice) + "]"
	text = fitView(text, columns-1-len([]rune(tag))-2)
	if focused {
		return inverse(text + "  " + tag)
	}
	if choice == types.RepairChoiceLeave {
		return text + "  " + dim(tag)
	}
	return text + "  " + cyan(tag)
}

// RepairFrame draws the complete settings repair screen.
func RepairFrame(screen RepairScreen, columns, rows int) string {
	lines := []string{}
	focus := 0
	pathWidth := 0
	for _, d := range screen.Defects {
		if len([]rune(d.Path)) > pathWidth {
			pathWidth = len([]rune(d.Path))
		}
	}
	for i, d := range screen.Defects {
		choice := types.RepairChoiceLeave
		if i < len(screen.Choices) {
			choice = screen.Choices[i]
		}
		focused := i == screen.FocusedIndex
		if focused {
			focus = len(lines)
		}
		lines = append(lines, repairLine(d, choice, focused, pathWidth, columns))
	}
	count := len(screen.Defects)
	headline := fmt.Sprintf("%d keys in this file cannot be read. Nothing changes until you save.", count)
	if count == 1 {
		headline = "1 key in this file cannot be read. Nothing changes until you save."
	}
	window := visibleWindow(lines, focus, max(3, rows-7))
	status := ""
	if screen.Status.Set {
		status = yellow(fitView(" "+screen.Status.Value, columns-1))
	}
	return strings.Join(append([]string{bold(" orch settings") + " " + red("repair") + "  " + dim(fitView(screen.File, max(0, columns-24))), dim(fitView(" "+headline, columns-1)), ""}, append(window, "", dim(fitView(" "+func() string {
		if screen.FocusedIndex < len(screen.Defects) {
			d := screen.Defects[screen.FocusedIndex]
			keys := []string{}
			if d.Suggestion.Set {
				keys = append(keys, "r")
			}
			if d.Expected != nil {
				keys = append(keys, "s")
			}
			if d.Path != "" {
				keys = append(keys, "d")
			}
			keys = append(keys, "l")
			return "offers: " + strings.Join(keys, " ")
		}
		return ""
	}(), columns-1)), dim(fitView(" up/down move | r rename | s set | d drop | l leave | enter save | esc quit without saving", columns-1)), status)...), "\n")
}

// SettingsFrame assembles the complete settings editor frame.
func SettingsFrame(screen SettingsScreen, columns, rows int, overlay []string, keybar string) string {
	visible := VisibleEntryIndices(screen.Entries, screen.Filter)
	lines, focus := listLines(screen, visible, columns)
	focused := ViewEntry{}
	hasFocus := screen.FocusedIndex >= 0 && screen.FocusedIndex < len(screen.Entries)
	if hasFocus {
		focused = screen.Entries[screen.FocusedIndex]
	}
	filter := []string{}
	if screen.Searching {
		filter = []string{cyan(" search: " + screen.Filter + "_")}
	} else if screen.Filter != "" {
		filter = []string{cyan(" filter: "+screen.Filter) + dim("  / edit | esc clear")}
	}
	budget := max(3, rows-(1+len(filter)+1+1+1+1+len(overlay)+1+1))
	window := visibleWindow(lines, focus, budget)
	if len(window) == 0 {
		window = append(window, dim(" no settings match "+mustJSON(screen.Filter)))
	}
	global := "global " + screen.Files.Global
	files := "editing " + global
	if screen.Files.Local.Set {
		local := "local " + screen.Files.Local.Value
		if screen.Editing == "local" {
			files = "editing " + local + "  (keys not set here show " + global + ")"
		} else {
			files = "editing " + global + "  (" + local + " overrides it here)"
		}
	}
	help := dim(" ")
	project := ""
	if hasFocus {
		help = dim(" " + focused.Spec.Help)
		if focused.Source.Kind == "project" {
			project = dim(fitView(" global value, which the local value replaces here: "+DisplaySetting(focused.Source.Overrides, focused.Spec.Type), columns-1))
		}
	}
	frame := []string{bold(" orch settings") + "  " + dim(fitView(files, max(0, columns-17)))}
	frame = append(frame, filter...)
	frame = append(frame, "")
	frame = append(frame, window...)
	frame = append(frame, "", help, project)
	frame = append(frame, overlay...)
	frame = append(frame, dim(" "+keybar))
	if screen.Status.Set {
		frame = append(frame, yellow(" "+screen.Status.Value))
	} else {
		frame = append(frame, "")
	}
	return strings.Join(frame, "\n")
}
func mustJSON(text string) string { b, _ := json.Marshal(text); return string(b) }
