package settings

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// SettingValueResult is one typed-in value read against a setting's kind: Ok with its Value, or
// refused with the Reason. A refused result has no Value, and an accepted one has no Reason.
type SettingValueResult struct {
	Ok     bool   `json:"ok"`
	Value  any    `json:"value"`
	Reason string `json:"reason,omitempty"`
}

// wholePattern matches a whole number as typed: an optional minus sign, then digits only.
var wholePattern = regexp.MustCompile(`^-?\d+$`)

// decimalPattern matches a number as typed: an optional minus sign, digits, and an optional fraction.
var decimalPattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// accepted is a value the setting takes.
func accepted(value any) SettingValueResult {
	return SettingValueResult{Ok: true, Value: value}
}

// rejected is a value the setting refuses, and why.
func rejected(reason string) SettingValueResult {
	return SettingValueResult{Reason: reason}
}

// parseBooleanSetting reads "true" or "false".
func parseBooleanSetting(input string) SettingValueResult {
	switch input {
	case "true":
		return accepted(true)
	case "false":
		return accepted(false)
	}
	return rejected("expected true or false")
}

// NumberNoun names what a number setting takes, as words: "an integer" or "a number".
func NumberNoun(kind types.SettingKind) string {
	if kind.Whole != nil && *kind.Whole {
		return "an integer"
	}
	return "a number"
}

// ParseNumberSetting parses one typed-in value against a number kind: `none` when the kind takes it,
// a whole number when the kind is whole, and within the kind's minimum and maximum.
func ParseNumberSetting(kind types.SettingKind, input string) SettingValueResult {
	noun := NumberNoun(kind)
	if kind.None != nil && *kind.None && input == "none" {
		return accepted(nil)
	}
	pattern := decimalPattern
	if kind.Whole != nil && *kind.Whole {
		pattern = wholePattern
	}
	if !pattern.MatchString(input) {
		if kind.None != nil && *kind.None {
			return rejected("expected " + noun + " or none")
		}
		return rejected("expected " + noun)
	}
	value, _ := strconv.ParseFloat(input, 64)
	if kind.Whole != nil && *kind.Whole && !isSafeInteger(value) {
		return rejected("expected a safe integer")
	}
	if kind.Min != nil && value < *kind.Min {
		return rejected("expected " + noun + " >= " + jsNumber(*kind.Min))
	}
	if kind.Max != nil && value > *kind.Max {
		return rejected("expected " + noun + " <= " + jsNumber(*kind.Max))
	}
	return accepted(value)
}

// isSafeInteger reports whether value is an integer JavaScript holds exactly: |value| <= 2^53 - 1.
func isSafeInteger(value float64) bool {
	return value == math.Trunc(value) && math.Abs(value) <= 1<<53-1
}

// jsNumber writes a number the way JavaScript's String does: zero without a sign, and an exponent
// only outside the range 1e-6 to 1e21 with no zero padding.
func jsNumber(value float64) string {
	if value == 0 {
		return "0"
	}
	if abs := math.Abs(value); abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(value, 'e', -1, 64), "e")
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}

// parseChoiceSetting reads exactly one of the kind's choices.
func parseChoiceSetting(kind types.SettingKind, input string) SettingValueResult {
	if slices.Contains(kind.Choices, input) {
		return accepted(input)
	}
	return rejected("expected one of: " + strings.Join(kind.Choices, ", "))
}

// parseTextSetting reads any text that is not empty.
func parseTextSetting(input string) SettingValueResult {
	if len(input) > 0 {
		return accepted(input)
	}
	return rejected("expected non-empty text")
}

// trimJS removes the whitespace and line terminators JavaScript's trim removes from both ends.
func trimJS(text string) string {
	return strings.TrimFunc(text, isJSSpace)
}

// isJSSpace reports whether r is whitespace or a line terminator to JavaScript's trim.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// parseMultiSetting reads comma-separated values, each trimmed, and every one must be a choice.
func parseMultiSetting(kind types.SettingKind, input string) SettingValueResult {
	values := []string{}
	for _, part := range strings.Split(input, ",") {
		if value := trimJS(part); value != "" {
			values = append(values, value)
		}
	}
	invalid := 0
	for _, value := range values {
		if !slices.Contains(kind.Choices, value) {
			invalid++
		}
	}
	if len(values) == 0 || invalid > 0 {
		return rejected("expected comma-separated values from: " + strings.Join(kind.Choices, ", "))
	}
	return accepted(values)
}

// parseSinksSetting reads a JSON array of sinks. A sink carries a command line and a state list, so
// it is typed as JSON here and picked off a screen everywhere else.
func parseSinksSetting(kind types.SettingKind, input string) SettingValueResult {
	expected := `expected a JSON array of sinks, each {"id": one of ` + strings.Join(kind.Choices, ", ") + `}`
	var value any
	if err := json.Unmarshal([]byte(input), &value); err != nil {
		return rejected(expected)
	}
	if _, ok := value.([]any); !ok {
		return rejected(expected)
	}
	return accepted(value)
}

// parseListSetting reads a JSON array or object.
func parseListSetting(input string) SettingValueResult {
	const expected = "expected a JSON array or object"
	var value any
	if err := json.Unmarshal([]byte(input), &value); err != nil {
		return rejected(expected)
	}
	switch value.(type) {
	case []any, map[string]any:
		return accepted(value)
	}
	return rejected(expected)
}

// ParseSettingValue parses one typed-in value against a setting's declared kind. The single parser
// for every entry path: `orch settings <key> <value>` and the interactive editor both read user text
// through this, so a value one accepts the other cannot refuse.
func ParseSettingValue(spec types.SettingSpec, input string) SettingValueResult {
	kind := spec.Type
	switch kind.Kind {
	case types.SettingKindBoolean:
		return parseBooleanSetting(input)
	case types.SettingKindNumber:
		return ParseNumberSetting(kind, input)
	case types.SettingKindChoice:
		return parseChoiceSetting(kind, input)
	case types.SettingKindMulti:
		return parseMultiSetting(kind, input)
	case types.SettingKindSinks:
		return parseSinksSetting(kind, input)
	case types.SettingKindText, types.SettingKindPrompt, types.SettingKindSigner:
		return parseTextSetting(input)
	case types.SettingKindModels, types.SettingKindCompaction, types.SettingKindLineup, types.SettingKindList:
		return parseListSetting(input)
	default:
		panic(fmt.Sprintf("unknown setting kind %q", kind.Kind))
	}
}
