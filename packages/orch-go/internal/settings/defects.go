package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// rawSettings is what a settings file's text holds: nothing when there is no file, the parsed
// value, or the reason the text is not JSON.
type rawSettings struct {
	found bool
	// parsed is the value with its keys in the order the file wrote them.
	parsed *schema.Value
	// plain is the same value as encoding/json decodes it, for reading a value at a path.
	plain  any
	broken *string
}

func rawSettingsOf(text *string) rawSettings {
	if text == nil {
		return rawSettings{}
	}
	var plain any
	if err := json.Unmarshal([]byte(*text), &plain); err != nil {
		message := util.ErrorMessage(err)
		return rawSettings{found: true, broken: &message}
	}
	parsed, err := schema.Decode([]byte(*text))
	if err != nil {
		message := util.ErrorMessage(err)
		return rawSettings{found: true, broken: &message}
	}
	return rawSettings{found: true, parsed: parsed, plain: plain}
}

// readSettingsText is a settings file's text, or nil when there is no such file.
func readSettingsText(file string) (*string, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := string(data)
	return &text, nil
}

func readRawSettings(file string) (rawSettings, error) {
	text, err := readSettingsText(file)
	if err != nil {
		return rawSettings{}, err
	}
	return rawSettingsOf(text), nil
}

// issuePathKey is a path through the settings as the dotted key it names.
func issuePathKey(path []any) string {
	parts := make([]string, len(path))
	for i, step := range path {
		parts[i] = fmt.Sprint(step)
	}
	return strings.Join(parts, ".")
}

// SettingsDefectsIn is what this build cannot read in a settings file's text, nil for no file.
func SettingsDefectsIn(text *string) []types.SettingsDefect {
	raw := rawSettingsOf(text)
	if !raw.found {
		return []types.SettingsDefect{}
	}
	if raw.broken != nil {
		return []types.SettingsDefect{{Path: "", Value: nil, Problem: "not valid JSON: " + *raw.broken}}
	}
	check := CheckSettingsKeys(raw.parsed)
	defects := make([]types.SettingsDefect, 0, len(check.Typos)+len(check.Result.Issues))
	for _, typo := range check.Typos {
		meant := typo.Meant
		defects = append(defects, types.SettingsDefect{Path: strings.Join(typo.Key.At, "."), Value: typo.Key.Value, Problem: "not a settings key", Suggestion: &meant})
	}
	if check.Result.Success {
		return defects
	}
	for _, issue := range check.Result.Issues {
		path := issuePathKey(issue.Path())
		defect := types.SettingsDefect{Path: path, Value: util.ValueAtPath(raw.plain, issue.Path()), Problem: issue.Message()}
		if expected := PinnedSchemaValue(path); expected != nil {
			defect.Expected = json.RawMessage(schema.Encode(expected))
		}
		defects = append(defects, defect)
	}
	return defects
}

// SettingsDefects is what this build cannot read: bad JSON, a misspelled key, or a bad value. A key
// another build wrote is not a defect.
func SettingsDefects(file string) ([]types.SettingsDefect, error) {
	text, err := readSettingsText(file)
	if err != nil {
		return nil, err
	}
	return SettingsDefectsIn(text), nil
}

// IgnoredSettingsKeys are the keys another build wrote, newer or older: this build keeps them on
// disk and ignores them.
func IgnoredSettingsKeys(file string) ([]string, error) {
	raw, err := readRawSettings(file)
	if err != nil {
		return nil, err
	}
	if !raw.found || raw.broken != nil {
		return []string{}, nil
	}
	ignored := CheckSettingsKeys(raw.parsed).Ignored
	keys := make([]string, len(ignored))
	for i, key := range ignored {
		keys[i] = strings.Join(key.At, ".")
	}
	return keys, nil
}
