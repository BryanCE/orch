package js_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"math"
	"regexp"
	"slices"
	"testing"
)

func TestNumber(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{0, "0"},
		{-0.0, "0"},
		{1.5, "1.5"},
		{-2.5, "-2.5"},
		{120000, "120000"},
		{1000000, "1000000"},
		{9007199254740991, "9007199254740991"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{0.000001, "0.000001"},
		{123456789012345680000, "123456789012345680000"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
	}
	for _, tt := range tests {
		if got := js.Number(tt.value); got != tt.want {
			t.Errorf("Number(%v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}

func TestQuoteEscapesOnlyWhatJSONStringifyEscapes(t *testing.T) {
	if got := js.Quote("a <&>\x01\b\f\n\r\t\"\\\u2028\u2029"); got != "\"a <&>\\u0001\\b\\f\\n\\r\\t\\\"\\\\\u2028\u2029\"" {
		t.Fatalf("Quote = %q", got)
	}
}

func TestIsSpace(t *testing.T) {
	for _, r := range []rune{
		0x09, 0x0D, // U+0009 to U+000D
		0x20,
		0xA0,
		0x1680,
		0x2000, 0x200A, // U+2000 to U+200A
		0x2028, 0x2029,
		0x202F,
		0x205F,
		0x3000,
		0xFEFF,
	} {
		if !js.IsSpace(r) {
			t.Errorf("IsSpace(%U) = false, want true", r)
		}
	}
	for _, r := range []rune{0x08, 0x0E, 0x85, 0x200B, 0x180E, 'a'} {
		if js.IsSpace(r) {
			t.Errorf("IsSpace(%U) = true, want false", r)
		}
	}
}

func TestSpaceClass(t *testing.T) {
	matches := regexp.MustCompile("^[" + js.SpaceClass + "]$")
	negated := regexp.MustCompile("^[^" + js.SpaceClass + "]$")
	for r := rune(0); r <= 0xFFFF; r++ {
		if matches.MatchString(string(r)) != js.IsSpace(r) {
			t.Errorf("[SpaceClass] matches %U = %v, IsSpace = %v", r, !js.IsSpace(r), js.IsSpace(r))
		}
		if negated.MatchString(string(r)) != !js.IsSpace(r) {
			t.Errorf("[^SpaceClass] matches %U = %v, IsSpace = %v", r, !js.IsSpace(r), js.IsSpace(r))
		}
	}
}

func TestTrim(t *testing.T) {
	if got := js.Trim("\ufeff\u00a0x\u00a0\ufeff"); got != "x" {
		t.Errorf("Trim = %q, want %q", got, "x")
	}
	if got := js.Trim("\u0085x\u0085"); got != "\u0085x\u0085" {
		t.Errorf("Trim = %q, want the text unchanged", got)
	}
	if got := js.TrimEnd("\ufeffx\u00a0"); got != "\ufeffx" {
		t.Errorf("TrimEnd = %q, want %q", got, "\ufeffx")
	}
	if got := js.TrimEnd("x\u0085"); got != "x\u0085" {
		t.Errorf("TrimEnd = %q, want the text unchanged", got)
	}
	if got := js.TrimEnd("a\u0085"); got != "a\u0085" {
		t.Errorf("TrimEnd = %q, want the text unchanged", got)
	}
}

func TestFields(t *testing.T) {
	if got := js.Fields(" a b\tc "); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Fields = %q, want [a b c]", got)
	}
	if got := js.Fields(" \t\u00a0\ufeff "); len(got) != 0 {
		t.Errorf("Fields of a blank text = %q, want none", got)
	}
	if got := js.Fields("a\u0085b"); !slices.Equal(got, []string{"a\u0085b"}) {
		t.Errorf("Fields = %q, want one field", got)
	}
}

func TestIsSafeInteger(t *testing.T) {
	tests := []struct {
		value float64
		want  bool
	}{
		{9007199254740991, true},
		{9007199254740992, false},
		{-9007199254740991, true},
		{1.5, false},
		{math.NaN(), false},
		{math.Inf(1), false},
	}
	for _, tt := range tests {
		if got := js.IsSafeInteger(tt.value); got != tt.want {
			t.Errorf("IsSafeInteger(%v) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestArrayIndex(t *testing.T) {
	valid := map[string]uint32{"0": 0, "10": 10, "4294967294": 4294967294}
	for key, want := range valid {
		if got, ok := js.ArrayIndex(key); !ok || got != want {
			t.Errorf("ArrayIndex(%q) = %d, %v, want %d, true", key, got, ok, want)
		}
	}
	for _, key := range []string{"", "01", "-1", "1.0", "4294967295", " 1"} {
		if got, ok := js.ArrayIndex(key); ok {
			t.Errorf("ArrayIndex(%q) = %d, true, want not an index", key, got)
		}
	}
}

func TestCopy(t *testing.T) {
	if js.Copy[string](nil) != nil {
		t.Fatal("Copy(nil) is not nil")
	}
	value := "token"
	copy := js.Copy(&value)
	if copy == nil || *copy != value {
		t.Fatalf("Copy(value) = %v, want %q", copy, value)
	}
	*copy = "changed"
	if value != "token" {
		t.Fatalf("Copy aliases input: value = %q", value)
	}
}

func TestConvert(t *testing.T) {
	if js.Convert[int, string](nil, func(value int) string { return js.Number(float64(value)) }) != nil {
		t.Fatal("Convert(nil) is not nil")
	}
	value := 42
	converted := js.Convert(&value, func(value int) string { return js.Number(float64(value)) })
	if converted == nil || *converted != "42" {
		t.Fatalf("Convert(value) = %v, want %q", converted, "42")
	}
}
