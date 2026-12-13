package adapters

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CodexNotifyEdit is the outcome of a targeted edit of the top-level notify key.
type CodexNotifyEdit struct {
	Status       string `json:"status"`
	Text         string `json:"text,omitempty"`
	ForeignValue string `json:"foreignValue,omitempty"`
}

// CodexNotifyShimPath returns the built notify shim inside a package root.
func CodexNotifyShimPath(root string) string {
	return filepath.Join(root, "dist", "scripts", "codex-notify.js")
}

// CodexNotifyArgv returns argv codex's notify config key should invoke under the declared runtime.
func CodexNotifyArgv(getenv func(string) string, shim string, runtimeValue runtime.OrchRuntime, scope types.ShimScope) []string {
	return runtime.RuntimeArgv(getenv, runtimeValue, shim, []string{}, scope)
}

var codexNotifyPattern = regexp.MustCompile(`^notify\s*=\s*(.+)$`)
var malformedNotifyPrefix = regexp.MustCompile(`^notify\s*=`)

// EditCodexNotifyConfig performs a targeted single-line edit of the top-level notify key.
func EditCodexNotifyConfig(raw string, argv []string) CodexNotifyEdit {
	desiredJSON, _ := json.Marshal(argv)
	desired := "notify = " + string(desiredJSON)
	var lines []string
	if strings.TrimSpace(raw) != "" {
		lines = regexp.MustCompile(`\r?\n`).Split(raw, -1)
	}
	inTable := false
	matchIndex := -1
	matchValue := ""
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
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
		candidate := strings.TrimSpace(match[1])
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
		if strings.HasPrefix(strings.TrimSpace(line), "[") {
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
