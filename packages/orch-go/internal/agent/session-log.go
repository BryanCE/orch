// Package agent handles agent session logs.
package agent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// setAsideSuffix is the suffix of the sibling name a session log is set aside under.
const setAsideSuffix = ".aside"

// SetAsideLog is a session log set aside while a new one is written.
type SetAsideLog struct {
	Path string
	Held bool
}

// OpenSessionLog creates an agent's session log, empty, when it does not exist.
func OpenSessionLog(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND, 0o666)
	if err != nil {
		return err
	}
	return file.Close()
}

// SetAsideSessionLog sets an agent's session log aside under a sibling name and creates the log empty.
func SetAsideSessionLog(path string) (*SetAsideLog, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	_, err := os.Stat(path)
	held := err == nil
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	aside := path + setAsideSuffix
	if held {
		if err := util.ReplaceFile(path, aside); err != nil {
			return nil, err
		}
	}
	if err := os.WriteFile(path, []byte{}, 0o666); err != nil {
		return nil, err
	}
	return &SetAsideLog{Path: path, Held: held}, nil
}

// Keep deletes the log that was set aside.
func (log *SetAsideLog) Keep() error { return os.Remove(log.Path + setAsideSuffix) }

// Restore puts the log that was set aside back over the new one.
func (log *SetAsideLog) Restore() error {
	if !log.Held {
		return nil
	}
	return util.ReplaceFile(log.Path+setAsideSuffix, log.Path)
}

// AppendSessionEntries appends normalized session entries as JSONL, creating their parent directory.
func AppendSessionEntries(path string, entries []orchd.SessionViewEntry) error {
	if len(entries) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := make([]byte, 0)
	for _, entry := range entries {
		encoded, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		data = append(data, encoded...)
		data = append(data, '\n')
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}

// parseSessionLog parses normalized JSONL entries, rejecting malformed lines by number.
func parseSessionLog(text string) ([]orchd.SessionViewEntry, error) {
	if text == "" {
		return []orchd.SessionViewEntry{}, nil
	}
	lines := strings.Split(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	entries := make([]orchd.SessionViewEntry, 0, len(lines))
	for index, line := range lines {
		var entry orchd.SessionViewEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil || (entry.Role != "user" && entry.Role != "assistant" && entry.Role != "tool") {
			return nil, sessionEntryError(index + 1)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func sessionEntryError(line int) error { return &sessionLogError{line: line} }

type sessionLogError struct{ line int }

func (e *sessionLogError) Error() string {
	return "Invalid session entry at line " + strconv.Itoa(e.line)
}
