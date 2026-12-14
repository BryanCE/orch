package adapters

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CodexNotifyEdit is the outcome of a targeted edit of the top-level notify key.
type CodexNotifyEdit struct {
	Status       string `json:"status"`
	Text         string `json:"text,omitempty"`
	ForeignValue string `json:"foreignValue,omitempty"`
}

// CodexNotifyShimPath returns the path of the Codex notify command, orch-codex-notify, beside the running executable.
func CodexNotifyShimPath() (string, error) {
	return util.Sibling(util.BinaryCodexNotify)
}

// CodexNotifyArgv returns argv codex's notify config key should invoke: the notify binary with no arguments of its own.
func CodexNotifyArgv() ([]string, error) {
	binary, err := CodexNotifyShimPath()
	if err != nil {
		return nil, err
	}
	return []string{binary}, nil
}

var codexNotifyPattern = regexp.MustCompile(`^notify[` + js.SpaceClass + `]*=[` + js.SpaceClass + `]*(.+)$`)
var malformedNotifyPrefix = regexp.MustCompile(`^notify[` + js.SpaceClass + `]*=`)
var codexConfigLineBreak = regexp.MustCompile(`\r?\n`)

// EditCodexNotifyConfig performs a targeted single-line edit of the top-level notify key.
func EditCodexNotifyConfig(raw string, argv []string) CodexNotifyEdit {
	desiredJSON, _ := json.Marshal(argv)
	desired := "notify = " + string(desiredJSON)
	var lines []string
	if js.Trim(raw) != "" {
		lines = codexConfigLineBreak.Split(raw, -1)
	}
	inTable := false
	matchIndex := -1
	matchValue := ""
	for index, line := range lines {
		trimmed := js.Trim(line)
		if strings.HasPrefix(trimmed, "[") {
			inTable = true
			continue
		}
		if inTable || strings.HasPrefix(trimmed, "#") {
			continue
		}
		match := codexNotifyPattern.FindStringSubmatch(trimmed)
		if match == nil {
			if malformedNotifyPrefix.MatchString(trimmed) {
				return CodexNotifyEdit{Status: "ambiguous"}
			}
			continue
		}
		candidate := js.Trim(match[1])
		if (strings.HasPrefix(candidate, "[") && !strings.HasSuffix(candidate, "]")) || (strings.HasPrefix(candidate, `"`) && !strings.HasSuffix(candidate, `"`)) || (strings.HasPrefix(candidate, "'") && !strings.HasSuffix(candidate, "'")) {
			return CodexNotifyEdit{Status: "ambiguous"}
		}
		if matchIndex != -1 {
			return CodexNotifyEdit{Status: "ambiguous"}
		}
		matchIndex, matchValue = index, candidate
	}
	if matchIndex == -1 {
		return CodexNotifyEdit{Status: "inserted", Text: insertCodexNotifyLine(lines, desired)}
	}
	if matchValue == "" || matchValue == "[]" || matchValue == `""` || matchValue == "''" {
		lines[matchIndex] = desired
		return CodexNotifyEdit{Status: "inserted", Text: normalizedNotifyLines(lines)}
	}
	if strings.Contains(matchValue, "codex-notify") {
		if matchValue == string(desiredJSON) {
			return CodexNotifyEdit{Status: "unchanged"}
		}
		lines[matchIndex] = desired
		return CodexNotifyEdit{Status: "replaced", Text: normalizedNotifyLines(lines)}
	}
	return CodexNotifyEdit{Status: "foreign", ForeignValue: matchValue}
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
