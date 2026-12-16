package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func decodeRaw(t *testing.T, text string) *schema.Value {
	t.Helper()
	value, err := schema.Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestWithKeysPutsKeysBackWhereTheirParentExists(t *testing.T) {
	root := decodeRaw(t, `{"queue":{"max_retries":2}}`)
	keys := []settings.UnknownKey{
		{At: []string{"queue", "future"}, Value: decodeRaw(t, `7`)},
		{At: []string{"gone", "future"}, Value: decodeRaw(t, `8`)},
		{At: []string{"top"}, Value: decodeRaw(t, `"x"`)},
	}
	restored := settings.WithKeys(root, keys)
	if got := string(schema.Encode(restored)); got != `{"queue":{"max_retries":2,"future":7},"top":"x"}` {
		t.Fatalf("restored = %s", got)
	}
	if got := string(schema.Encode(root)); got != `{"queue":{"max_retries":2}}` {
		t.Fatalf("WithKeys changed its root: %s", got)
	}
}

func TestValueAtPathWalksObjectsAndArrays(t *testing.T) {
	root := decodeRaw(t, `{"a":{"b":[10,20]}}`)
	if got := settings.ValueAtPath(root, []string{"a", "b", "1"}); got == nil || got.Num != 20 {
		t.Fatalf("value = %+v", got)
	}
	if got := settings.ValueAtPath(root, []string{"a", "missing", "x"}); got != nil {
		t.Fatalf("missing path gave %+v", got)
	}
	if got := settings.ValueAtPath(root, nil); got != root {
		t.Fatal("an empty path is the root")
	}
}

func TestCheckSettingsKeysSortsTyposFromIgnoredKeys(t *testing.T) {
	raw := decodeRaw(t, `{"retentoin":{"queue_days":3},"zzzz_key_from_a_newer_build":1}`)
	check, err := settings.CheckSettingsKeys(settings.TestRegistry(t), raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(check.Typos) != 1 || check.Typos[0].Meant != "retention" || check.Typos[0].Key.At[0] != "retentoin" {
		t.Fatalf("typos = %+v", check.Typos)
	}
	if len(check.Ignored) != 1 || check.Ignored[0].At[0] != "zzzz_key_from_a_newer_build" {
		t.Fatalf("ignored = %+v", check.Ignored)
	}
}

func TestCheckSettingsKeysFindsNothingInAFileOfDeclaredKeys(t *testing.T) {
	check, err := settings.CheckSettingsKeys(settings.TestRegistry(t), decodeRaw(t, `{}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(check.Typos) != 0 || len(check.Ignored) != 0 {
		t.Fatalf("check = %+v", check)
	}
}
