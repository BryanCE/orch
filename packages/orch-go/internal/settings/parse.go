package settings

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingValueResult is one typed-in value read against a setting's kind: Ok with its Value, or
// refused with the Reason. A refused result has no Value, and an accepted one has no Reason.
type settingValueResult struct {
	Ok     bool               `json:"ok"`
	Value  types.SettingValue `json:"value"`
	Reason string             `json:"reason,omitempty"`
}

// wholePattern matches a whole number as typed: an optional minus sign, then digits only.
var wholePattern = regexp.MustCompile(`^-?\d+$`)

// decimalPattern matches a number as typed: an optional minus sign, digits, and an optional fraction.
var decimalPattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// accepted is a value the setting takes.
func accepted(value types.SettingValue) settingValueResult {
	return settingValueResult{Ok: true, Value: value}
}

// rejected is a value the setting refuses, and why.
func rejected(reason string) settingValueResult {
	return settingValueResult{Reason: reason}
}

// parseBooleanSetting reads "true" or "false".
func parseBooleanSetting(input string) settingValueResult {
	switch input {
	case "true":
		return accepted(types.BooleanValue(true))
	case "false":
		return accepted(types.BooleanValue(false))
	}
	return rejected("expected true or false")
}

// numberNoun names what a number setting takes, as words: "an integer" or "a number".
func numberNoun(kind types.SettingKind) string {
	if kind.Whole.Set && kind.Whole.Value {
		return "an integer"
	}
	return "a number"
}

// ParseNumberSetting parses one typed-in value against a number kind: `none` when the kind takes it,
// a whole number when the kind is whole, and within the kind's minimum and maximum.
func ParseNumberSetting(kind types.SettingKind, input string) settingValueResult {
	noun := numberNoun(kind)
	if kind.None.Set && kind.None.Value && input == "none" {
		return accepted(types.UnsetValue{})
	}
	pattern := decimalPattern
	if kind.Whole.Set && kind.Whole.Value {
		pattern = wholePattern
	}
	if !pattern.MatchString(input) {
		if kind.None.Set && kind.None.Value {
			return rejected("expected " + noun + " or none")
		}
		return rejected("expected " + noun)
	}
	value, _ := strconv.ParseFloat(input, 64)
	if problem := numberOutOfBounds(kind, noun, value); problem != "" {
		return rejected(problem)
	}
	return accepted(types.NumberValue(value))
}

// numberOutOfBounds says why value breaks the kind's wholeness or range, or is empty when it does not.
func numberOutOfBounds(kind types.SettingKind, noun string, value float64) string {
	switch {
	case kind.Whole.Set && kind.Whole.Value && !js.IsSafeInteger(value):
		return "expected a safe integer"
	case kind.Min.Set && value < kind.Min.Value:
		return "expected " + noun + " >= " + js.Number(kind.Min.Value)
	case kind.Max.Set && value > kind.Max.Value:
		return "expected " + noun + " <= " + js.Number(kind.Max.Value)
	}
	return ""
}

// parseChoiceSetting reads exactly one of the kind's choices.
func parseChoiceSetting(kind types.SettingKind, input string) settingValueResult {
	if slices.Contains(kind.Choices, input) {
		return accepted(types.ChoiceValue(input))
	}
	return rejected("expected one of: " + strings.Join(kind.Choices, ", "))
}

// parseTextSetting reads any text that is not empty, as the value of the kind that holds text.
func parseTextSetting(kind types.SettingKind, input string) settingValueResult {
	if len(input) == 0 {
		return rejected("expected non-empty text")
	}
	switch kind.Kind {
	case types.SettingKindPrompt:
		return accepted(types.PromptValue(input))
	case types.SettingKindSigner:
		return accepted(types.SignerValue(input))
	case types.SettingKindBoolean, types.SettingKindNumber, types.SettingKindChoice, types.SettingKindText,
		types.SettingKindMulti, types.SettingKindSinks, types.SettingKindModels, types.SettingKindCompaction,
		types.SettingKindLineup, types.SettingKindList:
		return accepted(types.TextValue(input))
	}
	return accepted(types.TextValue(input))
}

// parseMultiSetting reads comma-separated values, each trimmed, and every one must be a choice.
func parseMultiSetting(kind types.SettingKind, input string) settingValueResult {
	values := []string{}
	for _, part := range strings.Split(input, ",") {
		if value := js.Trim(part); value != "" {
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
	return accepted(types.MultiValue(values))
}

// parseSinksSetting reads a JSON array of sinks. A sink carries a command line and a state list, so
// it is typed as JSON here and picked off a screen everywhere else.
func parseSinksSetting(kind types.SettingKind, input string) settingValueResult {
	tree, err := schema.Decode([]byte(input))
	if err != nil || tree.Kind != schema.Array {
		return rejected(`expected a JSON array of sinks, each {"id": one of ` + strings.Join(kind.Choices, ", ") + `}`)
	}
	return accepted(types.SinksValue{Tree: tree})
}

// parseListSetting reads a JSON array or object as the value of the kind that holds it.
func parseListSetting(kind types.SettingKind, input string) settingValueResult {
	const expected = "expected a JSON array or object"
	tree, err := schema.Decode([]byte(input))
	if err != nil || (tree.Kind != schema.Array && tree.Kind != schema.Object) {
		return rejected(expected)
	}
	value, err := types.SettingValueOf(kind.Kind, tree)
	if err != nil {
		return rejected(expected)
	}
	return accepted(value)
}

// ParseSettingValue parses one typed-in value against a setting's declared kind. The single parser
// for every entry path: `orch settings <key> <value>` and the interactive editor both read user text
// through this, so a value one accepts the other cannot refuse.
func ParseSettingValue(spec types.SettingSpec, input string) settingValueResult {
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
		return parseTextSetting(kind, input)
	case types.SettingKindModels, types.SettingKindCompaction, types.SettingKindLineup, types.SettingKindList:
		return parseListSetting(kind, input)
	default:
		return rejected(fmt.Sprintf("unknown setting kind %q", kind.Kind))
	}
}
