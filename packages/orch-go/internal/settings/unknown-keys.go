// A key this build's schema does not declare is a typo or an ignored key: one another build,
// newer or older, wrote. A typo is refused; an ignored key is kept on disk and not read, so a
// setting one build adds or drops never breaks another build that is still running.
package settings

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// UnknownKey is one key the schema does not declare, with the path to it and the value it holds.
type UnknownKey struct {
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
		default:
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
func unknownKeys(raw *schema.Value) []UnknownKey {
	result := SettingsFileSchema.SafeParse(raw)
	if result.Success {
		return []UnknownKey{}
	}
	keys := []UnknownKey{}
	for _, issue := range result.Issues {
		if issue.Code != "unrecognized_keys" {
			continue
		}
		for _, key := range issue.Keys {
			at := append(append([]string{}, issue.Path...), key)
			keys = append(keys, UnknownKey{At: at, Value: valueAtPath(raw, at)})
		}
	}
	return keys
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
func copyKeys(root *schema.Value, keys []UnknownKey, restore bool) *schema.Value {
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
func withoutKeys(root *schema.Value, keys []UnknownKey) *schema.Value {
	return copyKeys(root, keys, false)
}

// WithKeys is a deep copy of root with the keys put back, where their parent still exists.
func WithKeys(root *schema.Value, keys []UnknownKey) *schema.Value {
	return copyKeys(root, keys, true)
}

// Typo is an unknown key that misspells a declared one.
type Typo struct {
	Key   UnknownKey
	Meant string
}

// SettingsKeyCheck is the file validated without its unknown keys, and what each unknown key is.
type SettingsKeyCheck struct {
	// Result is the file validated without its unknown keys.
	Result  SettingsFileResult
	Typos   []Typo
	Ignored []UnknownKey
}

// typoMaxEdits is how many edits away a declared key may be and still be named as the one an unknown key meant.
func typoMaxEdits(file *SettingsFile) int {
	if file != nil && file.SettingsFile != nil && file.SettingsFile.TypoMaxEdits != nil {
		return int(*file.SettingsFile.TypoMaxEdits)
	}
	return int(SettingsDefaults().SettingsFile.TypoMaxEdits)
}

// CheckSettingsKeys validates the declared keys, and sorts each unknown key into a typo or an ignored key.
func CheckSettingsKeys(raw *schema.Value) SettingsKeyCheck {
	unknown := unknownKeys(raw)
	result := SettingsFileSchema.SafeParse(withoutKeys(raw, unknown))
	var data *SettingsFile
	if result.Success {
		data = &result.Data
	}
	maxEdits := typoMaxEdits(data)
	typos := []Typo{}
	ignored := []UnknownKey{}
	for _, key := range unknown {
		meant := MisspelledKey(strings.Join(key.At, "."), SchemaKeyPaths(), maxEdits)
		if meant == nil {
			ignored = append(ignored, key)
		} else {
			typos = append(typos, Typo{Key: key, Meant: *meant})
		}
	}
	return SettingsKeyCheck{Result: result, Typos: typos, Ignored: ignored}
}
