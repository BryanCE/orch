package settings_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func TestUnknownKeysParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/unknown-keys.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "withKeys":
				root := decodeParityValue(t, call.Args[0])
				keys := parity.Arg[[]settings.UnknownKey](t, call, 1)
				parity.Same(t, call, settings.WithKeys(root, keys))
			case "checkSettingsKeys":
				raw := decodeParityValue(t, call.Args[0])
				check, err := settings.CheckSettingsKeys(settings.TestRegistry(t), raw)
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, call, checkSettingsKeysParity(t, check))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

func checkSettingsKeysParity(t *testing.T, check settings.SettingsKeyCheck) map[string]any {
	t.Helper()
	unknownKeys := func(keys []settings.UnknownKey) []any {
		result := make([]any, len(keys))
		for i, key := range keys {
			var value any
			if err := json.Unmarshal(schema.Encode(key.Value), &value); err != nil {
				t.Fatalf("decode unknown setting value: %v", err)
			}
			result[i] = map[string]any{"at": key.At, "value": value}
		}
		return result
	}
	typos := make([]any, len(check.Typos))
	for i, typo := range check.Typos {
		key := unknownKeys([]settings.UnknownKey{typo.Key})[0]
		typos[i] = map[string]any{"key": key, "meant": typo.Meant}
	}
	result := map[string]any{"success": check.Result.Success}
	if !check.Result.Success {
		result["error"] = map[string]any{
			"name":    "ZodError",
			"message": (&schema.Error{Issues: check.Result.Issues}).Error(),
		}
	}
	return map[string]any{"result": result, "typos": typos, "ignored": unknownKeys(check.Ignored)}
}

func decodeParityValue(t *testing.T, raw []byte) *schema.Value {
	t.Helper()
	value, err := schema.Decode(raw)
	if err != nil {
		t.Fatalf("decode parity value: %v", err)
	}
	return value
}
