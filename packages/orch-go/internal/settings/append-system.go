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
	"unicode"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const APPEND_SYSTEM_KEY = "orchs.append_system_prompt"

// PromptEntry is one nonempty prompt entry with blank lines removed.
type PromptEntry = types.PromptEntry

// PromptEntryFromText is the text as one entry, its blank lines dropped. Null when nothing is left.
func PromptEntryFromText(text string) *PromptEntry {
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimRightFunc(line, func(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' })
		if strings.TrimSpace(line) != "" && strings.Trim(line, "\ufeff") != "" {
			kept = append(kept, line)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	value := PromptEntry(strings.TrimSpace(strings.Join(kept, "\n")))
	return &value
}

// PromptPath is an absolute path to a prompt entries file.
type PromptPath string

// PromptPathFrom resolves text as an absolute path: `~` expanded, a relative path resolved against base.
func PromptPathFrom(base, text string, getenv func(string) string) PromptPath {
	clean := filepath.Clean(shared.ExpandHome(getenv, strings.TrimSpace(text)))
	if !filepath.IsAbs(clean) {
		clean = filepath.Join(base, clean)
	}
	absolute, err := filepath.Abs(clean)
	if err != nil {
		return PromptPath(clean)
	}
	return PromptPath(absolute)
}

// PromptFile is one level's default or named prompt file.
type PromptFile interface {
	PromptFileKind() string
	PromptFilePath() PromptPath
}

// DefaultPromptFile is the default prompt file a clear operation deletes.
type DefaultPromptFile struct{ Path PromptPath }

func (DefaultPromptFile) PromptFileKind() string       { return "default" }
func (f DefaultPromptFile) PromptFilePath() PromptPath { return f.Path }

// NamedPromptFile is a file the user named in settings, which clear never deletes.
type NamedPromptFile struct{ Path PromptPath }

func (NamedPromptFile) PromptFileKind() string       { return "named" }
func (f NamedPromptFile) PromptFilePath() PromptPath { return f.Path }

// PromptEntries are one level's prompt file and its entries in order.
type PromptEntries struct {
	File    PromptFile    `json:"file"`
	Entries []PromptEntry `json:"entries"`
}

type promptLevel struct {
	directory string
	file      PromptFile
}

func defaultPromptFile(directory string) PromptFile {
	return DefaultPromptFile{Path: PromptPathFrom(directory, SettingsDefaults().Orchs.AppendSystemPrompt, func(string) string { return "" })}
}

func promptLevelFor(settingsFile string, named *string) promptLevel {
	directory := filepath.Dir(settingsFile)
	defaultName := SettingsDefaults().Orchs.AppendSystemPrompt
	if named == nil || *named == defaultName {
		return promptLevel{directory: directory, file: defaultPromptFile(directory)}
	}
	return promptLevel{directory: directory, file: NamedPromptFile{Path: PromptPathFrom(directory, *named, func(string) string { return "" })}}
}

func projectPromptLevel(project types.ProjectSettings) *promptLevel {
	if project.File == nil {
		return nil
	}
	var named *string
	if project.Values != nil {
		var values struct {
			Orchs *struct {
				AppendSystemPrompt *string `json:"append_system_prompt"`
			} `json:"orchs"`
		}
		if raw := project.Values["orchs"]; len(raw) != 0 {
			_ = json.Unmarshal(raw, &values.Orchs)
		}
		if values.Orchs != nil {
			named = values.Orchs.AppendSystemPrompt
		}
	}
	level := promptLevelFor(*project.File, named)
	return &level
}

func installPromptLevel(project types.ProjectSettings, installFile string) promptLevel {
	return promptLevelFor(installFile, &project.Settings.Orchs.AppendSystemPrompt)
}

var blankPromptLine = regexp.MustCompile(`\n\s*\n`)

func parsePromptEntries(text string) []PromptEntry {
	chunks := blankPromptLine.Split(text, -1)
	entries := make([]PromptEntry, 0, len(chunks))
	for _, chunk := range chunks {
		if shared.ContentText(chunk) == nil {
			continue
		}
		if entry := PromptEntryFromText(chunk); entry != nil {
			entries = append(entries, *entry)
		}
	}
	return entries
}

func readPromptEntries(file PromptFile) ([]PromptEntry, error) {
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

func writePromptEntries(file PromptFile, entries []PromptEntry) (PromptEntries, error) {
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

// AppendedEntries returns the entries for this project's agents, falling back to the install level when appropriate.
func AppendedEntries(project types.ProjectSettings, installFile string) ([]PromptEntry, error) {
	own := projectPromptLevel(project)
	if own != nil {
		entries, err := readPromptEntries(own.file)
		if err != nil {
			return nil, err
		}
		if len(entries) > 0 || own.file.PromptFileKind() == "named" {
			return entries, nil
		}
	}
	return readPromptEntries(installPromptLevel(project, installFile).file)
}

func managedPromptLevel(manager types.SettingsManager) (promptLevel, error) {
	scope := manager.Scope()
	switch scope.Kind() {
	case types.SettingsScopeKindInstall, types.SettingsScopeKindView:
		install := InstallManagerOf(manager)
		project, err := InstallOnlySettings(install)
		if err != nil {
			return promptLevel{}, err
		}
		return installPromptLevel(project, string(install.File())), nil
	case types.SettingsScopeKindProject:
		projectScope, ok := scope.(types.ProjectSettingsScope)
		if !ok {
			if pointer, yes := scope.(*types.ProjectSettingsScope); yes {
				projectScope = *pointer
			} else {
				return promptLevel{}, fmt.Errorf("unexpected project settings scope %T", scope)
			}
		}
		project, err := ManagedProjectSettings(manager, projectScope)
		if err != nil {
			return promptLevel{}, err
		}
		if level := projectPromptLevel(project); level != nil {
			return *level, nil
		}
		return installPromptLevel(project, string(projectScope.Install.File())), nil
	default:
		return promptLevel{}, fmt.Errorf("unknown settings scope %q", scope.Kind())
	}
}

// PromptEntriesFor returns this level's file and its entries.
func PromptEntriesFor(manager types.SettingsManager) (PromptEntries, error) {
	level, err := managedPromptLevel(manager)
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
func AddPromptEntry(manager types.SettingsManager, entry PromptEntry) (PromptEntries, error) {
	current, err := PromptEntriesFor(manager)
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
func RemovePromptEntry(manager types.SettingsManager, position int) (PromptEntries, error) {
	current, err := PromptEntriesFor(manager)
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

// ClearPromptEntries drops every entry this level adds and makes a project level fall back to the install level.
func ClearPromptEntries(ctx context.Context, manager types.SettingsManager) (PromptEntries, error) {
	level, err := managedPromptLevel(manager)
	if err != nil {
		return PromptEntries{}, err
	}
	if level.file.PromptFileKind() == "named" {
		if err := ClearSettingsValue(ctx, manager, APPEND_SYSTEM_KEY); err != nil {
			return PromptEntries{}, err
		}
	}
	return writePromptEntries(defaultPromptFile(level.directory), []PromptEntry{})
}

func isPromptFile(file PromptPath) bool {
	info, err := os.Stat(string(file))
	return err == nil && info.Mode().IsRegular()
}

// NamePromptFile makes file this level's file, creating it empty if needed.
func NamePromptFile(ctx context.Context, manager types.SettingsManager, file PromptPath) error {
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
	return WriteSettingsValue(ctx, manager, APPEND_SYSTEM_KEY, string(file))
}

// WriteAppendSystemPrompt writes a file path or one prompt entry, using the current directory as its base.
func WriteAppendSystemPrompt(ctx context.Context, manager types.SettingsManager, value any) error {
	base, err := os.Getwd()
	if err != nil {
		return err
	}
	return WriteAppendSystemPromptFrom(ctx, manager, value, base, os.Getenv)
}

// WriteAppendSystemPromptFrom writes a file path or one prompt entry, resolving relative paths against base.
func WriteAppendSystemPromptFrom(ctx context.Context, manager types.SettingsManager, value any, base string, getenv func(string) string) error {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return errors.New(APPEND_SYSTEM_KEY + " takes a file path or the text of one entry")
	}
	named := PromptPathFrom(base, text, getenv)
	if isPromptFile(named) {
		return NamePromptFile(ctx, manager, named)
	}
	entry := PromptEntryFromText(text)
	if entry == nil || !strings.ContainsAny(string(*entry), " \t\r\n\v\f") {
		return fmt.Errorf("%s: %s names no file. Give a file that exists, or the text of one entry.", APPEND_SYSTEM_KEY, strings.TrimSpace(text))
	}
	_, err := AddPromptEntry(manager, *entry)
	return err
}
