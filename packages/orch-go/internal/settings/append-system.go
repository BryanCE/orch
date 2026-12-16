package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const APPEND_SYSTEM_KEY = orchd.SettingsKeysAppendSystemPrompt

// PromptEntry is one nonempty prompt entry with blank lines removed.
type PromptEntry = types.PromptEntry

// PromptEntryFromText is the text as one entry, its blank lines dropped. Null when nothing is left.
func PromptEntryFromText(text string) *PromptEntry {
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		line = js.TrimEnd(line)
		if js.Trim(line) != "" {
			kept = append(kept, line)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	value := PromptEntry(js.Trim(strings.Join(kept, "\n")))
	return &value
}

// promptPath is an absolute path to a prompt entries file.
type promptPath string

// promptPathFrom resolves text as an absolute path: `~` expanded, a relative path resolved against base.
func promptPathFrom(base, text string, getenv func(string) string) promptPath {
	clean := filepath.Clean(shared.ExpandHome(getenv, js.Trim(text)))
	if !filepath.IsAbs(clean) {
		clean = filepath.Join(base, clean)
	}
	absolute, err := filepath.Abs(clean)
	if err != nil {
		return promptPath(clean)
	}
	return promptPath(absolute)
}

// promptFile is one level's default or named prompt file.
type promptFile interface {
	PromptFileKind() string
	PromptFilePath() promptPath
}

// DefaultPromptFile is the default prompt file a clear operation deletes.
type DefaultPromptFile struct{ Path promptPath }

func (DefaultPromptFile) PromptFileKind() string       { return "default" }
func (f DefaultPromptFile) PromptFilePath() promptPath { return f.Path }

// namedPromptFile is a file the user named in settings, which clear never deletes.
type namedPromptFile struct{ Path promptPath }

func (namedPromptFile) PromptFileKind() string       { return "named" }
func (f namedPromptFile) PromptFilePath() promptPath { return f.Path }

// PromptEntries are one level's prompt file and its entries in order.
type PromptEntries struct {
	File    promptFile    `json:"file"`
	Entries []PromptEntry `json:"entries"`
}

type promptLevel struct {
	directory string
	file      promptFile
}

func defaultPromptFile(reg *Registry, directory string) promptFile {
	return DefaultPromptFile{Path: promptPathFrom(directory, reg.Defaults().Orchs.AppendSystemPrompt, func(string) string { return "" })}
}

func promptLevelFor(reg *Registry, settingsFile string, named orchd.Optional[string]) promptLevel {
	directory := filepath.Dir(settingsFile)
	defaultName := reg.Defaults().Orchs.AppendSystemPrompt
	if !named.Set || named.Value == defaultName {
		return promptLevel{directory: directory, file: defaultPromptFile(reg, directory)}
	}
	return promptLevel{directory: directory, file: namedPromptFile{Path: promptPathFrom(directory, named.Value, func(string) string { return "" })}}
}

func projectPromptLevel(reg *Registry, project types.ProjectSettings) (*promptLevel, error) {
	if !project.File.Set {
		return nil, nil
	}
	var named orchd.Optional[string]
	if project.Values != nil {
		var values struct {
			Orchs *struct {
				AppendSystemPrompt orchd.Optional[string] `json:"append_system_prompt"`
			} `json:"orchs"`
		}
		if raw := project.Values["orchs"]; len(raw) != 0 {
			if err := json.Unmarshal(raw, &values.Orchs); err != nil {
				return nil, fmt.Errorf("%s: invalid orchs settings: %w", APPEND_SYSTEM_KEY, err)
			}
		}
		if values.Orchs != nil {
			named = values.Orchs.AppendSystemPrompt
		}
	}
	level := promptLevelFor(reg, project.File.Value, named)
	return &level, nil
}

func globalPromptLevel(reg *Registry, project types.ProjectSettings, globalFile string) promptLevel {
	return promptLevelFor(reg, globalFile, orchd.Some(project.Settings.Orchs.AppendSystemPrompt))
}

var blankPromptLine = regexp.MustCompile(`\n[` + js.SpaceClass + `]*\n`)

func parsePromptEntries(text string) []PromptEntry {
	chunks := blankPromptLine.Split(text, -1)
	entries := make([]PromptEntry, 0, len(chunks))
	for _, chunk := range chunks {
		if js.Trim(chunk) == "" {
			continue
		}
		if entry := PromptEntryFromText(chunk); entry != nil {
			entries = append(entries, *entry)
		}
	}
	return entries
}

func readPromptEntries(file promptFile) ([]PromptEntry, error) {
	data, err := os.ReadFile(string(file.PromptFilePath()))
	if errors.Is(err, os.ErrNotExist) {
		return []PromptEntry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: cannot read %s: %s", APPEND_SYSTEM_KEY, file.PromptFilePath(), errnoCodeForSettings(err))
	}
	return parsePromptEntries(string(data)), nil
}

func errnoCodeForSettings(err error) string {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err.Error()
	}
	return err.Error()
}

func writePromptEntries(file promptFile, entries []PromptEntry) (PromptEntries, error) {
	name := string(file.PromptFilePath())
	if len(entries) == 0 && file.PromptFileKind() == "default" {
		if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return PromptEntries{}, err
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(name), 0o777); err != nil {
			return PromptEntries{}, err
		}
		text := ""
		if len(entries) != 0 {
			text = strings.Join(promptEntryStrings(entries), "\n\n") + "\n"
		}
		if err := os.WriteFile(name, []byte(text), 0o666); err != nil {
			return PromptEntries{}, err
		}
	}
	return PromptEntries{File: file, Entries: entries}, nil
}

func promptEntryStrings(entries []PromptEntry) []string {
	result := make([]string, len(entries))
	for i, entry := range entries {
		result[i] = string(entry)
	}
	return result
}

// AppendedEntries returns the entries for this project's agents, falling back to the global level when appropriate.
func AppendedEntries(reg *Registry, project types.ProjectSettings, globalFile string) ([]PromptEntry, error) {
	own, err := projectPromptLevel(reg, project)
	if err != nil {
		return nil, err
	}
	if own != nil {
		entries, err := readPromptEntries(own.file)
		if err != nil {
			return nil, err
		}
		if len(entries) > 0 || own.file.PromptFileKind() == "named" {
			return entries, nil
		}
	}
	return readPromptEntries(globalPromptLevel(reg, project, globalFile).file)
}

func managedPromptLevel(reg *Registry, manager types.SettingsManager) (promptLevel, error) {
	switch scope := manager.Scope().(type) {
	case types.GlobalSettingsScope, *types.GlobalSettingsScope, types.ViewSettingsScope, *types.ViewSettingsScope:
		global := GlobalManagerOf(manager)
		project, err := GlobalOnlySettings(global)
		if err != nil {
			return promptLevel{}, err
		}
		return globalPromptLevel(reg, project, string(global.File())), nil
	case types.ProjectSettingsScope:
		return projectManagedPromptLevel(reg, manager, scope)
	case *types.ProjectSettingsScope:
		return projectManagedPromptLevel(reg, manager, *scope)
	default:
		return promptLevel{}, fmt.Errorf("unknown settings scope %T", scope)
	}
}

// projectManagedPromptLevel is the prompt level of a manager that writes a project file: the project's
// own level, or its global file's when the project holds none.
func projectManagedPromptLevel(reg *Registry, manager types.SettingsManager, scope types.ProjectSettingsScope) (promptLevel, error) {
	project, err := ManagedProjectSettings(reg, manager, scope)
	if err != nil {
		return promptLevel{}, err
	}
	level, err := projectPromptLevel(reg, project)
	if err != nil {
		return promptLevel{}, err
	}
	if level != nil {
		return *level, nil
	}
	return globalPromptLevel(reg, project, string(scope.Global.File())), nil
}

// PromptEntriesFor returns this level's file and its entries.
func PromptEntriesFor(reg *Registry, manager types.SettingsManager) (PromptEntries, error) {
	level, err := managedPromptLevel(reg, manager)
	if err != nil {
		return PromptEntries{}, err
	}
	entries, err := readPromptEntries(level.file)
	if err != nil {
		return PromptEntries{}, err
	}
	return PromptEntries{File: level.file, Entries: entries}, nil
}

// AddPromptEntry adds an entry at the end unless the level already holds it.
func AddPromptEntry(reg *Registry, manager types.SettingsManager, entry PromptEntry) (PromptEntries, error) {
	current, err := PromptEntriesFor(reg, manager)
	if err != nil {
		return PromptEntries{}, err
	}
	for _, existing := range current.Entries {
		if existing == entry {
			return current, nil
		}
	}
	return writePromptEntries(current.File, append(current.Entries, entry))
}

// RemovePromptEntry removes the entry at position, counted from 1 as orch settings prompt lists them.
func RemovePromptEntry(reg *Registry, manager types.SettingsManager, position int) (PromptEntries, error) {
	current, err := PromptEntriesFor(reg, manager)
	if err != nil {
		return PromptEntries{}, err
	}
	if position < 1 || position > len(current.Entries) {
		return PromptEntries{}, fmt.Errorf("No prompt entry %d in %s: it holds %d.", position, current.File.PromptFilePath(), len(current.Entries))
	}
	entries := append([]PromptEntry{}, current.Entries[:position-1]...)
	entries = append(entries, current.Entries[position:]...)
	return writePromptEntries(current.File, entries)
}

// ClearPromptEntries drops every entry this level adds and makes a project level fall back to the global level.
func ClearPromptEntries(reg *Registry, ctx context.Context, manager types.SettingsManager) (PromptEntries, error) {
	level, err := managedPromptLevel(reg, manager)
	if err != nil {
		return PromptEntries{}, err
	}
	if level.file.PromptFileKind() == "named" {
		if err := clearSettingsValue(reg, ctx, manager, APPEND_SYSTEM_KEY); err != nil {
			return PromptEntries{}, err
		}
	}
	return writePromptEntries(defaultPromptFile(reg, level.directory), []PromptEntry{})
}

func isPromptFile(file promptPath) bool {
	info, err := os.Stat(string(file))
	return err == nil && info.Mode().IsRegular()
}

// namePromptFile makes file this level's file, creating it empty if needed.
func namePromptFile(reg *Registry, ctx context.Context, manager types.SettingsManager, file promptPath) error {
	if err := os.MkdirAll(filepath.Dir(string(file)), 0o777); err != nil {
		return err
	}
	handle, err := os.OpenFile(string(file), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		return err
	}
	if err := handle.Close(); err != nil {
		return err
	}
	value, err := orchjson.JsonValueFrom(string(file))
	if err != nil {
		return err
	}
	return WriteSettingsValue(reg, ctx, manager, APPEND_SYSTEM_KEY, value)
}

// writeAppendSystemPrompt writes a file path or one prompt entry, using the current directory as its base.
func writeAppendSystemPrompt(reg *Registry, ctx context.Context, manager types.SettingsManager, text string) error {
	base, err := os.Getwd()
	if err != nil {
		return err
	}
	return WriteAppendSystemPromptFrom(reg, ctx, manager, text, base, os.Getenv)
}

// WriteAppendSystemPromptFrom writes a file path or one prompt entry, resolving relative paths against base.
func WriteAppendSystemPromptFrom(reg *Registry, ctx context.Context, manager types.SettingsManager, text string, base string, getenv func(string) string) error {
	if js.Trim(text) == "" {
		return errors.New(APPEND_SYSTEM_KEY + " takes a file path or the text of one entry")
	}
	named := promptPathFrom(base, text, getenv)
	if isPromptFile(named) {
		return namePromptFile(reg, ctx, manager, named)
	}
	entry := PromptEntryFromText(text)
	if entry == nil || strings.IndexFunc(string(*entry), js.IsSpace) < 0 {
		return fmt.Errorf("%s: %s names no file. Give a file that exists, or the text of one entry.", APPEND_SYSTEM_KEY, js.Trim(text))
	}
	_, err := AddPromptEntry(reg, manager, *entry)
	return err
}
