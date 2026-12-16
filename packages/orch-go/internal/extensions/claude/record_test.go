package claude_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"math"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// recordOf parses data as a JSON object for a test.
func recordOf(t *testing.T, data string) *record {
	t.Helper()
	value, err := schema.Decode([]byte(data))
	if err != nil {
		t.Fatalf("Decode(%s): %v", data, err)
	}
	switch record := fromSchema(value).(type) {
	case *record:
		return record
	case nullValue, boolValue, numberValue, textValue, listValue, nil:
		t.Fatalf("%s is not a JSON object", data)
	}
	t.Fatalf("%s is not a JSON object", data)
	return nil
}

// recordFromJSON reads data as a record, or nil when it is no object.
func recordFromJSON(data []byte) (*record, bool) {
	value, err := schema.Decode(data)
	if err != nil {
		return nil, false
	}
	switch record := fromSchema(value).(type) {
	case *record:
		return record, true
	case nullValue, boolValue, numberValue, textValue, listValue, nil:
		return nil, false
	}
	return nil, false
}

// payloadFrom reads data as a hook payload for a test.
func payloadFrom(t *testing.T, data string) hookPayload {
	t.Helper()
	return payloadOf(recordOf(t, data))
}

// pointerTo returns a pointer to a copy of text, for a test's optional text argument.
func pointerTo(text string) *string {
	return &text
}

func TestStringifyKeyOrder(t *testing.T) {
	record := recordOf(t, `{"b":1,"2":"x","a":true,"1":null,"c":[1.5,"q"]}`)
	got := string(record.json())
	if want := `{"1":null,"2":"x","b":1,"a":true,"c":[1.5,"q"]}`; got != want {
		t.Fatalf("Stringify = %s, want %s", got, want)
	}
}

func TestNumbers(t *testing.T) {
	tests := []struct {
		value float64
		json  string
	}{
		{120000, "120000"},
		{1.5, "1.5"},
		{-0.0, "0"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{0.000001, "0.000001"},
		{math.Inf(1), "null"},
	}
	for _, tt := range tests {
		var b strings.Builder
		numberValue(tt.value).writeJSON(&b)
		if got := b.String(); got != tt.json {
			t.Errorf("Stringify(%v) = %s, want %s", tt.value, got, tt.json)
		}
	}
}

func TestRecordSetDeleteKeepsPlaces(t *testing.T) {
	record := newRecord()
	record.Set("a", numberValue(1))
	record.Set("b", numberValue(2))
	record.Set("a", numberValue(3))
	record.delete("b")
	record.Set("c", nullValue{})
	got := string(record.json())
	if want := `{"a":3,"c":null}`; got != want {
		t.Fatalf("Stringify = %s, want %s", got, want)
	}
}
