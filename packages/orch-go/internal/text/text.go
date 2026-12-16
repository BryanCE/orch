// Package text provides string helpers with TypeScript-compatible UTF-16 lengths.
package text

import (
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// textValue returns a non-blank string field, trimmed; absent when missing, blank, or not a string.
func textValue(value orchd.JsonValue) orchd.Optional[string] {
	text, ok := orchjson.JsonValueText(value)
	if !ok {
		return orchd.Optional[string]{}
	}
	return TextString(text)
}

// TextString returns a non-blank string, trimmed; absent when it is blank.
func TextString(value string) orchd.Optional[string] {
	return orchd.NonEmpty(js.Trim(value))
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

// truncateOptional applies Truncate over an optional field: absent in, absent out.
func truncateOptional(value orchd.JsonValue, max int) orchd.Optional[string] {
	return truncated(textValue(value), max)
}

// TruncateStringOptional applies Truncate over an optional Go string: blank in, absent out.
func TruncateStringOptional(value string, max int) orchd.Optional[string] {
	return truncated(TextString(value), max)
}

// truncated applies Truncate to a held text: absent in, absent out.
func truncated(text orchd.Optional[string], max int) orchd.Optional[string] {
	return orchd.Maybe(Truncate(text.Value, max), text.Set)
}

// IsNameUnderAny reports whether name is one of roots or nested under one using separator.
func IsNameUnderAny(name string, roots []string, separator string) bool {
	return slices.ContainsFunc(roots, func(root string) bool { return name == root || strings.HasPrefix(name, root+separator) })
}

// FirstNonEmptyText returns the first held, non-empty value, or an empty string.
func FirstNonEmptyText(values ...orchd.Optional[string]) string {
	for _, value := range values {
		if value.Value != "" {
			return value.Value
		}
	}
	return ""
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
