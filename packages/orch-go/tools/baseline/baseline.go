// Package baseline keeps the findings a check accepted when it landed. A baseline only shrinks: a finding
// it does not hold fails the check, and a line whose finding is gone from the code is pruned.
package baseline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
)

// Read reads the baseline at path, or returns no lines when the file does not exist. shape names what
// one line holds, for the error a malformed file gets.
func Read(path string, shape string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	if err := json.Unmarshal(data, &lines); err != nil {
		return nil, fmt.Errorf("%s must be a JSON array of %s strings: %w", path, shape, err)
	}
	return lines, nil
}

// Exists reports whether a baseline file is at path.
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

// Write writes the lines as an indented JSON array, with a trailing newline.
func Write(path string, lines []string) error {
	if lines == nil {
		lines = []string{}
	}
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(lines); err != nil {
		return err
	}
	return os.WriteFile(path, data.Bytes(), 0o644)
}

// Ratchet splits the current findings into those the baseline does not hold, and the baseline lines
// whose finding is gone from the code.
func Ratchet(current, held []string) (added, stale []string) {
	for _, line := range current {
		if !slices.Contains(held, line) {
			added = append(added, line)
		}
	}
	for _, line := range held {
		if !slices.Contains(current, line) {
			stale = append(stale, line)
		}
	}
	return added, stale
}
