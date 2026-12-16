// A key this build's schema does not declare is a typo or an ignored key: one another build,
// newer or older, wrote. A typo is refused; an ignored key is kept on disk and not read, so a
// setting one build adds or drops never breaks another build that is still running.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingsFileResult is a settings file checked against the global file schema: the file as the
// schema outputs it when the check passes, and the issues when it does not.
type settingsFileResult struct {
	Success bool
	// Data is the file the schema output, as a typed value.
	Data types.SettingsFile
	// Output is the file the schema output, with its keys in the schema's order.
	Output *schema.Value
	Issues []schema.Issue
}

// safeParseSettingsFile checks a raw settings root against the global file schema. A nil raw is an absent value.
func (r *Registry) safeParseSettingsFile(raw *schema.Value) (settingsFileResult, error) {
	var encoded []byte
	if raw != nil {
		encoded = schema.Encode(raw)
	}
	output, err := r.files.Global(encoded)
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			return settingsFileResult{Issues: invalid.Issues}, nil
		}
		// The value was encoded just above, so the schema reads it; any other error is a defect of the embedded schema.
		return settingsFileResult{}, fmt.Errorf("settings file schema: %w", err)
	}
	result := settingsFileResult{Success: true}
	if err := json.Unmarshal(output, &result.Data); err != nil {
		return settingsFileResult{}, fmt.Errorf("settings file schema: its output is not a settings file: %w", err)
	}
	decoded, err := schema.Decode(output)
	if err != nil {
		return settingsFileResult{}, fmt.Errorf("settings file schema: its output is not JSON: %w", err)
	}
	result.Output = decoded
	return result, nil
}

// unrecognizedKeysOf is the keys named by the message of an unrecognized_keys issue.
func unrecognizedKeysOf(message string) []string {
	listed := strings.TrimPrefix(strings.TrimPrefix(message, "Unrecognized keys: "), "Unrecognized key: ")
	listed = strings.TrimSuffix(strings.TrimPrefix(listed, `"`), `"`)
	return strings.Split(listed, `", "`)
}

// pathSteps is an issue's path as the keys and indexes it names, in text.
func pathSteps(path []schema.PathStep) []string {
	steps := make([]string, len(path))
	for index, step := range path {
		switch value := step.(type) {
		case schema.PathKey:
			steps[index] = string(value)
		case schema.PathIndex:
			steps[index] = fmt.Sprint(int(value))
		}
	}
	return steps
}

// unknownKey is one key the schema does not declare, with the path to it and the value it holds.
type unknownKey struct {
	At    []string
	Value *schema.Value
}

// valueAtPath is the value a path of keys reaches in a JSON value, or nil when a step is missing.
func valueAtPath(root *schema.Value, path []string) *schema.Value {
	current := root
	for _, step := range path {
		if current == nil {
			return nil
		}
		switch current.Kind {
		case schema.Object:
			current = current.Get(step)
		case schema.Array:
			index, ok := arrayIndexOf(step)
			if !ok || index >= len(current.Items) {
				return nil
			}
			current = current.Items[index]
		case schema.Null, schema.Bool, schema.Number, schema.String:
			return nil
		}
	}
	return current
}

// arrayIndexOf reads a path step as an index into an array.
func arrayIndexOf(step string) (int, bool) {
	if step == "" || (len(step) > 1 && step[0] == '0') {
		return 0, false
	}
	index := 0
	for _, char := range step {
		if char < '0' || char > '9' {
			return 0, false
		}
		index = index*10 + int(char-'0')
	}
	return index, true
}

// unknownKeys is every key in the raw file that this build's schema does not declare.
func (r *Registry) unknownKeys(raw *schema.Value) ([]unknownKey, error) {
	result, err := r.safeParseSettingsFile(raw)
	if err != nil {
		return nil, err
	}
	if result.Success {
		return []unknownKey{}, nil
	}
	keys := []unknownKey{}
	for _, issue := range result.Issues {
		if issue.Code() != "unrecognized_keys" {
			continue
		}
		for _, key := range unrecognizedKeysOf(issue.Message()) {
			at := append(pathSteps(issue.Path()), key)
			keys = append(keys, unknownKey{At: at, Value: valueAtPath(raw, at)})
		}
	}
	return keys, nil
}

// parentAt is the object a key sits in, or nil when that is not an object.
func parentAt(root *schema.Value, at []string) *schema.Value {
	parent := valueAtPath(root, at[:len(at)-1])
	if parent == nil || parent.Kind != schema.Object {
		return nil
	}
	return parent
}

// cloneValue is a deep copy of a JSON value.
func cloneValue(value *schema.Value) *schema.Value {
	if value == nil {
		return nil
	}
	copied := *value
	if value.Items != nil {
		copied.Items = make([]*schema.Value, len(value.Items))
		for i, item := range value.Items {
			copied.Items[i] = cloneValue(item)
		}
	}
	if value.Keys != nil {
		copied.Keys = append([]string{}, value.Keys...)
	}
	if value.Fields != nil {
		copied.Fields = make(map[string]*schema.Value, len(value.Fields))
		for key, field := range value.Fields {
			copied.Fields[key] = cloneValue(field)
		}
	}
	return &copied
}

// deleteKey removes a key from an object, keeping the order of the others.
func deleteKey(object *schema.Value, name string) {
	if _, held := object.Fields[name]; !held {
		return
	}
	delete(object.Fields, name)
	kept := make([]string, 0, len(object.Keys))
	for _, key := range object.Keys {
		if key != name {
			kept = append(kept, key)
		}
	}
	object.Keys = kept
}

// copyKeys copies root, removing the keys or restoring them where their parent exists.
func copyKeys(root *schema.Value, keys []unknownKey, restore bool) *schema.Value {
	copied := cloneValue(root)
	for _, key := range keys {
		if len(key.At) == 0 {
			continue
		}
		parent := parentAt(copied, key.At)
		name := key.At[len(key.At)-1]
		if parent == nil {
			continue
		}
		if restore {
			parent.Set(name, cloneValue(key.Value))
		} else {
			deleteKey(parent, name)
		}
	}
	return copied
}

// withoutKeys is a deep copy of root without the keys.
func withoutKeys(root *schema.Value, keys []unknownKey) *schema.Value {
	return copyKeys(root, keys, false)
}

// WithKeys is a deep copy of root with the keys put back, where their parent still exists.
func WithKeys(root *schema.Value, keys []unknownKey) *schema.Value {
	return copyKeys(root, keys, true)
}

// Typo is an unknown key that misspells a declared one.
type Typo struct {
	Key   unknownKey
	Meant string
}

// settingsKeyCheck is the file validated without its unknown keys, and what each unknown key is.
type settingsKeyCheck struct {
	// Result is the file validated without its unknown keys.
	Result  settingsFileResult
	Typos   []Typo
	Ignored []unknownKey
}

// typoMaxEdits is how many edits away a declared key may be and still be named as the one an unknown key meant.
func typoMaxEdits(reg *Registry, file *types.SettingsFile) int {
	if file != nil && file.SettingsFile != nil && file.SettingsFile.TypoMaxEdits.Set {
		return int(file.SettingsFile.TypoMaxEdits.Value)
	}
	return int(reg.Defaults().SettingsFile.TypoMaxEdits)
}

// CheckSettingsKeys validates the declared keys, and sorts each unknown key into a typo or an ignored key.
func CheckSettingsKeys(reg *Registry, raw *schema.Value) (settingsKeyCheck, error) {
	unknown, err := reg.unknownKeys(raw)
	if err != nil {
		return settingsKeyCheck{}, err
	}
	result, err := reg.safeParseSettingsFile(withoutKeys(raw, unknown))
	if err != nil {
		return settingsKeyCheck{}, err
	}
	var data *types.SettingsFile
	if result.Success {
		data = &result.Data
	}
	maxEdits := typoMaxEdits(reg, data)
	typos := []Typo{}
	ignored := []unknownKey{}
	for _, key := range unknown {
		meant := MisspelledKey(strings.Join(key.At, "."), reg.schemaKeyPaths(), maxEdits)
		if !meant.Set {
			ignored = append(ignored, key)
		} else {
			typos = append(typos, Typo{Key: key, Meant: meant.Value})
		}
	}
	return settingsKeyCheck{Result: result, Typos: typos, Ignored: ignored}, nil
}
