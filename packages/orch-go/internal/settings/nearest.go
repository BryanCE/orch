// Package settings is the Go port of packages/orch/src/settings: the matcher that finds the valid key
// a misspelled one meant, the parser of one typed-in value, and the repair screen's state.
package settings

import (
	"cmp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"sort"
	"strings"
	"unicode/utf16"
)

// collationOrder lists the ASCII characters in the order ICU's root collation, which localeCompare
// uses, sorts them: whitespace, then punctuation and symbols, then digits. Letters follow it.
const collationOrder = "\t\n\v\f\r _-,;:!?.'\"()[]{}@*/\\&#%`^+<=>|~$0123456789"

// swapped reports whether the characters at i-1 and i-2 of left are the characters at j-1 and j-2 of right, swapped.
func swapped(left, right []uint16, i, j int) bool {
	return i > 1 && j > 1 && left[i-1] == right[j-2] && left[i-2] == right[j-1]
}

// editDistance is the edit distance where two swapped neighbours count as one edit, like one added or dropped letter. It counts UTF-16 code units.
func editDistance(needle, key string) int {
	left := utf16.Encode([]rune(needle))
	right := utf16.Encode([]rune(key))
	var before []int
	previous := make([]int, len(right)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(left); i++ {
		current := make([]int, len(right)+1)
		current[0] = i
		for j := 1; j <= len(right); j++ {
			cost := 1
			if left[i-1] == right[j-1] {
				cost = 0
			}
			edit := min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
			if swapped(left, right, i, j) {
				edit = min(edit, before[j-2]+1)
			}
			current[j] = edit
		}
		before = previous
		previous = current
	}
	return previous[len(right)]
}

// sliceEnd is where JavaScript's slice(0, end) stops in an array of length n: a negative end counts from the end.
func sliceEnd(end, n int) int {
	if end < 0 {
		end = max(end+n, 0)
	}
	return min(end, n)
}

// collationWeight is the primary weight of one rune: its place in collationOrder, then the ASCII
// letters with case ignored, then every other rune by code point.
func collationWeight(r rune) int {
	if index := strings.IndexRune(collationOrder, r); index >= 0 {
		return index
	}
	if r >= 'A' && r <= 'Z' {
		r += 'a' - 'A'
	}
	if r >= 'a' && r <= 'z' {
		return len(collationOrder) + int(r-'a')
	}
	return len(collationOrder) + 26 + int(r)
}

// isUpper reports whether r is an ASCII capital letter.
func isUpper(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

// localeCompare orders two strings as localeCompare does under ICU's root collation: by the primary
// weights first, then with lowercase before uppercase. Only ASCII is ordered exactly as ICU orders it.
func localeCompare(left, right string) int {
	l, r := []rune(left), []rune(right)
	for i := 0; i < len(l) && i < len(r); i++ {
		if a, b := collationWeight(l[i]), collationWeight(r[i]); a != b {
			return cmp.Compare(a, b)
		}
	}
	if len(l) != len(r) {
		return cmp.Compare(len(l), len(r))
	}
	for i := range l {
		if a, b := isUpper(l[i]), isUpper(r[i]); a != b {
			if a {
				return 1
			}
			return -1
		}
	}
	return 0
}

// NearestKeys returns the limit closest candidates, nearest first.
func NearestKeys(needle string, candidates []string, limit int) []string {
	type entry struct {
		key      string
		distance int
	}
	entries := make([]entry, len(candidates))
	for i, key := range candidates {
		entries[i] = entry{key: key, distance: editDistance(needle, key)}
	}
	sort.SliceStable(entries, func(a, b int) bool {
		if entries[a].distance != entries[b].distance {
			return entries[a].distance < entries[b].distance
		}
		return localeCompare(entries[a].key, entries[b].key) < 0
	})
	end := sliceEnd(limit, len(entries))
	keys := make([]string, 0, end)
	for _, entry := range entries[:end] {
		keys = append(keys, entry.key)
	}
	return keys
}

// misspelledKey returns the key needle misspells within maxEdits edits, or absent when every key is further.
func misspelledKey(needle string, candidates []string, maxEdits int) orchd.Optional[string] {
	nearest := NearestKeys(needle, candidates, 1)
	if len(nearest) == 0 || editDistance(needle, nearest[0]) > maxEdits {
		return orchd.Optional[string]{}
	}
	return orchd.Some(nearest[0])
}
