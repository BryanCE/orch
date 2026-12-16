package settings

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
	broken orchd.Optional[string]
}

func rawSettingsOf(text orchd.Optional[string]) rawSettings {
	if !text.Set {
		return rawSettings{}
	}
	parsed, err := schema.Decode([]byte(text.Value))
	if err != nil {
		message := err.Error()
		return rawSettings{found: true, broken: orchd.Some(message)}
	}
	return rawSettings{found: true, parsed: parsed}
}

// ReadProjectFile reads a settings file's text, or returns an absent text when there is no such file.
func ReadProjectFile(file string) (orchd.Optional[string], error) {
	data, err := util.ReadShared(file)
	if errors.Is(err, os.ErrNotExist) {
		return orchd.Optional[string]{}, nil
	}
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(string(data)), nil
}

func readRawSettings(file string) (rawSettings, error) {
	text, err := ReadProjectFile(file)
	if err != nil {
		return rawSettings{}, err
	}
	return rawSettingsOf(text), nil
}

// issuePathKey is a path through the settings as the dotted key it names.
func issuePathKey(path []schema.PathStep) string {
	return strings.Join(pathSteps(path), ".")
}

// SettingsDefectsIn is what this build cannot read in a settings file's text, nil for no file.
func SettingsDefectsIn(reg *Registry, text orchd.Optional[string]) ([]types.SettingsDefect, error) {
	raw := rawSettingsOf(text)
	if !raw.found {
		return []types.SettingsDefect{}, nil
	}
	if raw.broken.Set {
		return []types.SettingsDefect{{Path: "", Problem: "not valid JSON: " + raw.broken.Value}}, nil
	}
	check, err := checkSettingsKeys(reg, raw.parsed)
	if err != nil {
		return nil, err
	}
	defects := make([]types.SettingsDefect, 0, len(check.Typos)+len(check.Result.Issues))
	for _, typo := range check.Typos {
		meant := typo.Meant
		defects = append(defects, types.SettingsDefect{Path: strings.Join(typo.Key.At, "."), Value: typo.Key.Value, Problem: "not a settings key", Suggestion: orchd.Some(meant)})
	}
	if check.Result.Success {
		return defects, nil
	}
	for _, issue := range check.Result.Issues {
		path := issuePathKey(issue.Path())
		defect := types.SettingsDefect{Path: path, Value: valueAtPath(raw.parsed, pathSteps(issue.Path())), Problem: issue.Message()}
		if expected := reg.pinnedSchemaValue(path); expected != nil {
			defect.Expected = json.RawMessage(schema.Encode(expected))
		}
		defects = append(defects, defect)
	}
	return defects, nil
}

// SettingsDefects is what this build cannot read: bad JSON, a misspelled key, or a bad value. A key
// another build wrote is not a defect.
func SettingsDefects(reg *Registry, file string) ([]types.SettingsDefect, error) {
	text, err := ReadProjectFile(file)
	if err != nil {
		return nil, err
	}
	return SettingsDefectsIn(reg, text)
}

// IgnoredSettingsKeys are the keys another build wrote, newer or older: this build keeps them on
// disk and ignores them.
func IgnoredSettingsKeys(reg *Registry, file string) ([]string, error) {
	raw, err := readRawSettings(file)
	if err != nil {
		return nil, err
	}
	if !raw.found || raw.broken.Set {
		return []string{}, nil
	}
	check, err := checkSettingsKeys(reg, raw.parsed)
	if err != nil {
		return nil, err
	}
	keys := make([]string, len(check.Ignored))
	for i, key := range check.Ignored {
		keys[i] = strings.Join(key.At, ".")
	}
	return keys, nil
}
