package adapters

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// codexNotifyEdit is the outcome of a targeted edit of the top-level notify key.
type codexNotifyEdit struct {
	Status       string `json:"status"`
	Text         string `json:"text,omitempty"`
	ForeignValue string `json:"foreignValue,omitempty"`
}

// codexNotifyArgv returns argv codex's notify config key should invoke: the notify binary with no arguments of its own.
func codexNotifyArgv() ([]string, error) {
	binary, err := util.Sibling(util.BinaryCodexNotify)
	if err != nil {
		return nil, err
	}
	return []string{binary}, nil
}

var codexNotifyPattern = regexp.MustCompile(`^notify[` + js.SpaceClass + `]*=[` + js.SpaceClass + `]*(.+)$`)
var malformedNotifyPrefix = regexp.MustCompile(`^notify[` + js.SpaceClass + `]*=`)
var codexConfigLineBreak = regexp.MustCompile(`\r?\n`)

// editCodexNotifyConfig performs a targeted single-line edit of the top-level notify key.
func editCodexNotifyConfig(raw string, argv []string) codexNotifyEdit {
	desiredJSON, _ := json.Marshal(argv)
	desired := "notify = " + string(desiredJSON)
	var lines []string
	if js.Trim(raw) != "" {
		lines = codexConfigLineBreak.Split(raw, -1)
	}
	matchIndex, matchValue, ambiguous := topLevelNotify(lines)
	if ambiguous {
		return codexNotifyEdit{Status: "ambiguous"}
	}
	if matchIndex == -1 {
		return codexNotifyEdit{Status: "inserted", Text: insertCodexNotifyLine(lines, desired)}
	}
	if slices.Contains([]string{"", "[]", `""`, "''"}, matchValue) {
		lines[matchIndex] = desired
		return codexNotifyEdit{Status: "inserted", Text: normalizedNotifyLines(lines)}
	}
	if strings.Contains(matchValue, "codex-notify") {
		if matchValue == string(desiredJSON) {
			return codexNotifyEdit{Status: "unchanged"}
		}
		lines[matchIndex] = desired
		return codexNotifyEdit{Status: "replaced", Text: normalizedNotifyLines(lines)}
	}
	return codexNotifyEdit{Status: "foreign", ForeignValue: matchValue}
}

// topLevelNotify finds the one notify line above the first table: its index, or -1, and its value.
// A malformed, unclosed or repeated notify line makes the file ambiguous.
func topLevelNotify(lines []string) (int, string, bool) {
	matchIndex, matchValue := -1, ""
	for index, line := range lines {
		trimmed := js.Trim(line)
		if strings.HasPrefix(trimmed, "[") {
			break
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		match := codexNotifyPattern.FindStringSubmatch(trimmed)
		if match == nil {
			if malformedNotifyPrefix.MatchString(trimmed) {
				return -1, "", true
			}
			continue
		}
		candidate := js.Trim(match[1])
		if unclosedValue(candidate) || matchIndex != -1 {
			return -1, "", true
		}
		matchIndex, matchValue = index, candidate
	}
	return matchIndex, matchValue, false
}

// unclosedValue reports whether a TOML value opens a list or a string it does not close on its line.
func unclosedValue(candidate string) bool {
	return slices.ContainsFunc([][2]string{{"[", "]"}, {`"`, `"`}, {"'", "'"}}, func(pair [2]string) bool {
		return strings.HasPrefix(candidate, pair[0]) && !strings.HasSuffix(candidate, pair[1])
	})
}

func insertCodexNotifyLine(lines []string, desired string) string {
	insertAt := len(lines)
	for index, line := range lines {
		if strings.HasPrefix(js.Trim(line), "[") {
			insertAt = index
			break
		}
	}
	next := append([]string{}, lines[:insertAt]...)
	next = append(next, desired)
	next = append(next, lines[insertAt:]...)
	return normalizedNotifyLines(next)
}

func normalizedNotifyLines(lines []string) string {
	return strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
}
