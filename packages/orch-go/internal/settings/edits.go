// What one settings write changed, as the leaves it set and dropped. The CLI writes into its copy
// of a file; orchd takes the change as these edits and applies them to the file as it is now, so
// two writers of different keys keep each other's change, and orchd rules on exactly the keys
// that changed.
package settings

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingsEdit is one leaf a write set or dropped: a repair of kind set or drop.
type settingsEdit = types.SettingsRepair

// isRecordValue reports whether a value is a JSON object.
func isRecordValue(value *schema.Value) bool {
	return value != nil && value.Kind == schema.Object
}

// rootOf is the JSON root of a settings file's text, or an empty root for a file that is not there.
func rootOf(file string, text orchd.Optional[string]) (*schema.Value, error) {
	if !text.Set {
		return &schema.Value{Kind: schema.Object, Fields: map[string]*schema.Value{}}, nil
	}
	root, err := schema.Decode([]byte(text.Value))
	if err != nil {
		return nil, fmt.Errorf("%s is not JSON, so orch cannot tell what changed in it: %s", file, err.Error())
	}
	return root, nil
}

// sameValue reports whether two values print the same as JSON. An absent value prints as nothing.
func sameValue(left, right *schema.Value) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return string(schema.Encode(left)) == string(schema.Encode(right))
}

// setEdit is an edit that sets the leaf at path to value.
func setEdit(path []string, value *schema.Value) settingsEdit {
	joined := strings.Join(path, ".")
	return settingsEdit{Kind: types.SettingsRepairSet, Path: orchd.Some(joined), Value: json.RawMessage(schema.Encode(value))}
}

// dropEdit is an edit that drops the leaf at path.
func dropEdit(path []string) settingsEdit {
	joined := strings.Join(path, ".")
	return settingsEdit{Kind: types.SettingsRepairDrop, Path: orchd.Some(joined)}
}

// walkEdits adds the edits that turn base into next at path.
func walkEdits(path []string, base, next *schema.Value, edits *[]settingsEdit) {
	if isRecordValue(base) || isRecordValue(next) {
		walkRecordEdits(path, base, next, edits)
		return
	}
	if sameValue(base, next) {
		return
	}
	if next == nil {
		*edits = append(*edits, dropEdit(path))
		return
	}
	*edits = append(*edits, setEdit(path, next))
}

// walkRecordEdits adds the edits at path where base or next is an object: a whole set where the
// object is replaced or arrives empty, else a walk of every key either side holds.
func walkRecordEdits(path []string, base, next *schema.Value, edits *[]settingsEdit) {
	if len(path) > 0 && setsWhole(base, next) {
		*edits = append(*edits, setEdit(path, next))
		return
	}
	if len(path) > 0 && !isRecordValue(base) && base != nil {
		*edits = append(*edits, dropEdit(path))
	}
	before, after := recordOrEmpty(base), recordOrEmpty(next)
	for _, key := range unionKeys(before, after) {
		walkEdits(append(append([]string{}, path...), key), before.Get(key), after.Get(key), edits)
	}
}

// setsWhole reports whether next replaces an object with a value that is not one, or arrives as an
// empty object, which has no leaves to walk and would be dropped unless set whole.
func setsWhole(base, next *schema.Value) bool {
	if !isRecordValue(next) {
		return next != nil
	}
	return len(next.Keys) == 0 && !isRecordValue(base)
}

// unionKeys are the keys of before then after, each once.
func unionKeys(before, after *schema.Value) []string {
	seen := map[string]bool{}
	keys := []string{}
	for _, key := range append(append([]string{}, before.Keys...), after.Keys...) {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

// recordOrEmpty is value when it is an object, else an empty object.
func recordOrEmpty(value *schema.Value) *schema.Value {
	if isRecordValue(value) {
		return value
	}
	return &schema.Value{Kind: schema.Object, Fields: map[string]*schema.Value{}}
}

// SettingsEdits is the leaves `next` sets or drops against `base`: the text a writer read and the
// text it made. The schema version is the file's own, so it is never an edit.
func SettingsEdits(file string, base orchd.Optional[string], next string) ([]settingsEdit, error) {
	before, err := rootOf(file, base)
	if err != nil {
		return nil, err
	}
	after, err := rootOf(file, orchd.Some(next))
	if err != nil {
		return nil, err
	}
	all := []settingsEdit{}
	walkEdits([]string{}, before, after, &all)
	edits := []settingsEdit{}
	for _, edit := range all {
		if edit.Path.Value != schema_version_key {
			edits = append(edits, edit)
		}
	}
	return edits, nil
}

// EditedKey is the registry key an edited leaf belongs to, or the leaf's own path when no
// registered key holds it.
func EditedKey(reg *Registry, path string) string {
	held := ""
	found := false
	for _, spec := range reg.specs {
		key := spec.Key
		if (path == key || strings.HasPrefix(path, key+".")) && (!found || len(key) > len(held)) {
			held = key
			found = true
		}
	}
	if found {
		return held
	}
	return path
}

// EditedKeys is each key the edits change, once, in the order they first change it.
func EditedKeys(reg *Registry, edits []settingsEdit) []string {
	keys := []string{}
	seen := map[string]bool{}
	for _, edit := range edits {
		key := EditedKey(reg, edit.Path.Value)
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}
