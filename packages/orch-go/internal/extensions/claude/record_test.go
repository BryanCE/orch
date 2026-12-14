package claude

import (
	"math"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// recordOf parses data as a JSON object for a test.
func recordOf(t *testing.T, data string) *Record {
	t.Helper()
	value, err := schema.Decode([]byte(data))
	if err != nil {
		t.Fatalf("Decode(%s): %v", data, err)
	}
	record, ok := fromValue(value).(*Record)
	if !ok {
		t.Fatalf("%s is not a JSON object", data)
	}
	return record
}

// pointerTo returns a pointer to a copy of text, for a test's optional text argument.
func pointerTo(text string) *string {
	return &text
}

func TestStringifyKeyOrder(t *testing.T) {
	record := recordOf(t, `{"b":1,"2":"x","a":true,"1":null,"c":[1.5,"q"]}`)
	got, err := Stringify(record)
	if err != nil {
		t.Fatal(err)
	}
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
		got, err := Stringify(tt.value)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.json {
			t.Errorf("Stringify(%v) = %s, want %s", tt.value, got, tt.json)
		}
	}
}

func TestRecordSetDeleteKeepsPlaces(t *testing.T) {
	record := NewRecord()
	record.Set("a", 1.0)
	record.Set("b", 2.0)
	record.Set("a", 3.0)
	record.Delete("b")
	record.Set("c", nil)
	got, err := Stringify(record)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"a":3,"c":null}`; got != want {
		t.Fatalf("Stringify = %s, want %s", got, want)
	}
}
