package status_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"reflect"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// keysOf returns the keys of the JSON object in text, in the order they appear.
func keysOf(t *testing.T, text string) []string {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	if _, err := decoder.Token(); err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		var key string
		switch held := token.(type) {
		case string:
			key = held
		default:
			t.Fatalf("an object key read as %v", token)
		}
		keys = append(keys, key)
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// fieldsOf returns the raw value of each key of the JSON object in text.
func fieldsOf(t *testing.T, text string) map[string]json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

// containsKey reports whether key is one of keys.
func containsKey(keys []string, key string) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func TestStatusJSONKeyOrder(t *testing.T) {
	rows := rowsOf(t, `[{"key":"a","spawnedBy":"b","spaceId":"s","alive":true},{"key":"b","lease":{"holderId":"a","holderAlive":true},"alive":false}]`)
	fleet := orchd.FleetNames{Agents: map[string]string{"a": "Ay", "b": "Bee"}, Spaces: map[string]string{"s": "Space"}}
	text := status.StatusJSONText(fleet, rows, map[string]struct{}{})

	if got := keysOf(t, text); !reflect.DeepEqual(got, []string{"names", "rows"}) {
		t.Fatalf("top-level keys = %v, want names then rows", got)
	}
	top := fieldsOf(t, text)
	if got := keysOf(t, string(top["names"])); !reflect.DeepEqual(got, []string{"agents", "spaces"}) {
		t.Fatalf("names keys = %v, want agents then spaces", got)
	}
	nameFields := fieldsOf(t, string(top["names"]))
	if got := keysOf(t, string(nameFields["agents"])); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("names.agents = %v, want sorted keys", got)
	}
	if got := keysOf(t, string(nameFields["spaces"])); !reflect.DeepEqual(got, []string{"s"}) {
		t.Fatalf("names.spaces = %v, want s", got)
	}

	var rawRows []json.RawMessage
	if err := json.Unmarshal(top["rows"], &rawRows); err != nil {
		t.Fatal(err)
	}
	if len(rawRows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rawRows))
	}
	first := keysOf(t, string(rawRows[0]))
	want := []string{"key", "paneId", "managed", "name", "agent", "focused", "backendStatus", "backend", "host", "state", "task", "dispatchId", "lastText"}
	if len(first) < len(want) || !reflect.DeepEqual(first[:len(want)], want) {
		t.Fatalf("first row keys = %v, want %v first", first, want)
	}
	rowFields := fieldsOf(t, string(rawRows[0]))
	if got := keysOf(t, string(rowFields["host"])); !reflect.DeepEqual(got, []string{"id", "name", "os"}) {
		t.Fatalf("host keys = %v, want id, name, os", got)
	}
}
