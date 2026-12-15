// Package text provides string helpers with TypeScript-compatible UTF-16 lengths.
package text

import (
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TextValue returns a non-blank string field, trimmed; undefined when absent, blank, or not a string.
func TextValue(value orchd.JsonValue) *string {
	text, ok := orchjson.JsonValueText(value)
	if !ok {
		return nil
	}
	text = js.Trim(text)
	if text == "" {
		return nil
	}
	return &text
}

// TextString returns a non-blank string, trimmed.
func TextString(value string) *string {
	text := js.Trim(value)
	if text == "" {
		return nil
	}
	return &text
}

// Truncate shortens text to at most max characters, ellipsis included.
func Truncate(value string, max int) string {
	units := utf16.Encode([]rune(value))
	if len(units) <= max {
		return value
	}
	if max <= 3 {
		return fromUnits(slice(units, max))
	}
	return fromUnits(slice(units, max-3)) + "..."
}

// TruncateOptional applies Truncate over an optional field: undefined in, undefined out.
func TruncateOptional(value orchd.JsonValue, max int) *string {
	text := TextValue(value)
	if text == nil {
		return nil
	}
	result := Truncate(*text, max)
	return &result
}

// TruncateStringOptional applies Truncate over an optional Go string: blank in, nil out.
func TruncateStringOptional(value string, max int) *string {
	text := TextString(value)
	if text == nil {
		return nil
	}
	result := Truncate(*text, max)
	return &result
}

// IsNameUnderAny reports whether name is one of roots or nested under one using separator.
func IsNameUnderAny(name string, roots []string, separator string) bool {
	for _, root := range roots {
		if name == root || strings.HasPrefix(name, root+separator) {
			return true
		}
	}
	return false
}

// FirstNonEmptyText returns the first non-nil, non-empty value, or an empty string.
func FirstNonEmptyText(values ...*string) string {
	for _, value := range values {
		if value != nil && *value != "" {
			return *value
		}
	}
	return ""
}

// NonEmpty returns the value, or nil when it is the empty string: an empty environment variable or field names nothing.
func NonEmpty(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

func slice(units []uint16, end int) []uint16 {
	if end < 0 {
		end += len(units)
	}
	if end < 0 {
		end = 0
	}
	if end > len(units) {
		end = len(units)
	}
	return units[:cutPoint(units, end)]
}

// cutPoint returns the index to cut units at: one unit earlier when the cut would leave a high surrogate without its low surrogate.
func cutPoint(units []uint16, end int) int {
	if end <= 0 || end >= len(units) {
		return end
	}
	before, after := units[end-1], units[end]
	if before >= 0xD800 && before <= 0xDBFF && after >= 0xDC00 && after <= 0xDFFF {
		return end - 1
	}
	return end
}

func fromUnits(units []uint16) string { return string(utf16.Decode(units)) }
