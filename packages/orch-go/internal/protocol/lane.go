package protocol

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ParseLane reads a queue lane name as people choose it: non-blank, with no space at either end.
// The text is the lane when ok is true.
func ParseLane(text string) (types.Lane, bool) {
	if text == "" || strings.ContainsAny(text, "\n\r  ") {
		return "", false
	}
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	if isLaneSpace(first) || isLaneSpace(last) {
		return "", false
	}
	return types.Lane(text), true
}

// isLaneSpace reports whether a rune is whitespace as the JavaScript \s class counts it.
func isLaneSpace(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' }
