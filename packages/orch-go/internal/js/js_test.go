package js

import (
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
		if got := Number(tt.value); got != tt.want {
			t.Errorf("Number(%v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}

func TestQuoteEscapesOnlyWhatJSONStringifyEscapes(t *testing.T) {
	if got := Quote("a <&>\x01\b\f\n\r\t\"\\\u2028\u2029"); got != "\"a <&>\\u0001\\b\\f\\n\\r\\t\\\"\\\\\u2028\u2029\"" {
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
		if !IsSpace(r) {
			t.Errorf("IsSpace(%U) = false, want true", r)
		}
	}
	for _, r := range []rune{0x08, 0x0E, 0x85, 0x200B, 0x180E, 'a'} {
		if IsSpace(r) {
			t.Errorf("IsSpace(%U) = true, want false", r)
		}
	}
}

func TestSpaceClass(t *testing.T) {
	matches := regexp.MustCompile("^[" + SpaceClass + "]$")
	negated := regexp.MustCompile("^[^" + SpaceClass + "]$")
	for _, r := range []rune{0x09, 0x20, 0xA0, 0x2028, 0xFEFF} {
		if !matches.MatchString(string(r)) {
			t.Errorf("[SpaceClass] does not match %U", r)
		}
		if negated.MatchString(string(r)) {
			t.Errorf("[^SpaceClass] matches %U", r)
		}
	}
	for _, r := range []rune{0x85, 'a'} {
		if matches.MatchString(string(r)) {
			t.Errorf("[SpaceClass] matches %U", r)
		}
		if !negated.MatchString(string(r)) {
			t.Errorf("[^SpaceClass] does not match %U", r)
		}
	}
}

func TestTrim(t *testing.T) {
	if got := Trim("\ufeff\u00a0x\u00a0\ufeff"); got != "x" {
		t.Errorf("Trim = %q, want %q", got, "x")
	}
	if got := Trim("\u0085x\u0085"); got != "\u0085x\u0085" {
		t.Errorf("Trim = %q, want the text unchanged", got)
	}
	if got := TrimStart("\ufeffx\u00a0"); got != "x\u00a0" {
		t.Errorf("TrimStart = %q, want %q", got, "x\u00a0")
	}
	if got := TrimEnd("\ufeffx\u00a0"); got != "\ufeffx" {
		t.Errorf("TrimEnd = %q, want %q", got, "\ufeffx")
	}
	if got := TrimStart("\u0085x"); got != "\u0085x" {
		t.Errorf("TrimStart = %q, want the text unchanged", got)
	}
	if got := TrimEnd("x\u0085"); got != "x\u0085" {
		t.Errorf("TrimEnd = %q, want the text unchanged", got)
	}
	if got := TrimEnd("a\u0085"); got != "a\u0085" {
		t.Errorf("TrimEnd = %q, want the text unchanged", got)
	}
}

func TestFields(t *testing.T) {
	if got := Fields(" a b\tc "); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Fields = %q, want [a b c]", got)
	}
	if got := Fields(" \t\u00a0\ufeff "); len(got) != 0 {
		t.Errorf("Fields of a blank text = %q, want none", got)
	}
	if got := Fields("a\u0085b"); !slices.Equal(got, []string{"a\u0085b"}) {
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
		if got := IsSafeInteger(tt.value); got != tt.want {
			t.Errorf("IsSafeInteger(%v) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestArrayIndex(t *testing.T) {
	valid := map[string]uint32{"0": 0, "10": 10, "4294967294": 4294967294}
	for key, want := range valid {
		if got, ok := ArrayIndex(key); !ok || got != want {
			t.Errorf("ArrayIndex(%q) = %d, %v, want %d, true", key, got, ok, want)
		}
	}
	for _, key := range []string{"", "01", "-1", "1.0", "4294967295", " 1"} {
		if got, ok := ArrayIndex(key); ok {
			t.Errorf("ArrayIndex(%q) = %d, true, want not an index", key, got)
		}
	}
}

func TestCopy(t *testing.T) {
	if Copy[string](nil) != nil {
		t.Fatal("Copy(nil) is not nil")
	}
	value := "token"
	copy := Copy(&value)
	if copy == nil || *copy != value {
		t.Fatalf("Copy(value) = %v, want %q", copy, value)
	}
	*copy = "changed"
	if value != "token" {
		t.Fatalf("Copy aliases input: value = %q", value)
	}
}

func TestConvert(t *testing.T) {
	if Convert[int, string](nil, func(value int) string { return Number(float64(value)) }) != nil {
		t.Fatal("Convert(nil) is not nil")
	}
	value := 42
	converted := Convert(&value, func(value int) string { return Number(float64(value)) })
	if converted == nil || *converted != "42" {
		t.Fatalf("Convert(value) = %v, want %q", converted, "42")
	}
}

func TestSameOptional(t *testing.T) {
	value := "token"
	same := "token"
	other := "other"
	if !SameOptional[string](nil, nil) {
		t.Error("SameOptional(nil, nil) = false, want true")
	}
	if SameOptional[string](nil, &value) || SameOptional[string](&value, nil) {
		t.Error("SameOptional(nil, value) = true, want false")
	}
	if !SameOptional(&value, &same) {
		t.Error("SameOptional of equal values at different addresses = false, want true")
	}
	if SameOptional(&value, &other) {
		t.Error("SameOptional of different values = true, want false")
	}
}
