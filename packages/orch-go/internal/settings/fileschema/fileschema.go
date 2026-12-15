// Package fileschema rejects what the TypeScript side's settings file schemas reject, with the same
// error text. The schemas are SETTINGS_FILE_SCHEMA and PROJECT_SETTINGS_FILE_SCHEMA of
// packages/orch/src/settings/schema.ts, exported as JSON Schema and embedded here as SchemaJSON.
package fileschema

import (
	"errors"
	"fmt"
	"net/url"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// The names the exported schemas give the checks a JSON Schema cannot state (SETTINGS_CHECKS).
const (
	checkNoFixedPath    = "no-fixed-path"
	checkCommandPattern = "command-pattern"
	checkHTTPURL        = "http-url"
	checkRelativePath   = "relative-path"
)

// The messages of the two checks the settings schema words itself.
const (
	httpURLMessage      = "must be an http or https URL"
	relativePathMessage = "must be a relative path with no .. segment"
)

// file is one settings file schema, ready to check values.
type file struct {
	document *schema.Document
	root     *schema.Value
}

// Files are the global and the project settings file schemas, ready to check values.
type Files struct {
	global  file
	project file
}

// Load builds the two file schemas from document, the decoded SchemaJSON.
func Load(document *schema.Value) (Files, error) {
	global, globalErr := fileOf(document, "global")
	project, projectErr := fileOf(document, "project")
	return Files{global: global, project: project}, errors.Join(globalErr, projectErr)
}

func fileOf(document *schema.Value, name string) (file, error) {
	root := document.Get(name)
	if root == nil {
		return file{}, fmt.Errorf("fileschema: the embedded settings file schemas hold no %s schema", name)
	}
	checked := schema.New(root)
	noFixedPath := schema.Check{Message: policy.FixedPathMessage, OK: func(command string) bool { return !policy.FixedPathPattern.MatchString(command) }}
	checked.Register(checkNoFixedPath, noFixedPath)
	// A command pattern is a settings command first: the TypeScript schema refines one from the other.
	checked.Register(checkCommandPattern, noFixedPath, schema.Check{Message: policy.CommandPatternMessage, OK: policy.CommandWords.MatchString})
	checked.Register(checkHTTPURL, schema.Check{Message: httpURLMessage, OK: isHTTPURL})
	checked.Register(checkRelativePath, schema.Check{Message: relativePathMessage, OK: func(value string) bool {
		return isRelativePath(value, runtime.GOOS == "windows")
	}})
	return file{document: checked, root: root}, nil
}

// Global checks the root value of settings.json and returns it as the TypeScript schema's parse
// outputs it. The error of a value the schema rejects is a *schema.Error.
func (f Files) Global(raw []byte) ([]byte, error) {
	return f.global.document.Check(f.global.root, raw)
}

// Project checks the root value of a project's settings file the same way.
func (f Files) Project(raw []byte) ([]byte, error) {
	return f.project.document.Check(f.project.root, raw)
}

// isHTTPURL says whether JavaScript's `new URL(value)` parses value with the protocol http: or
// https:. It agrees with JavaScript on every URL a person writes for a webhook. The two parsers
// follow different standards, so they can differ on malformed text neither would be given on purpose.
func isHTTPURL(value string) bool {
	// JavaScript drops leading and trailing spaces and control characters before it parses.
	trimmed := strings.TrimFunc(value, func(r rune) bool { return r <= ' ' })
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return false
	}
	// `http:host/path` has no slashes and JavaScript still reads host as the host.
	return parsed.Host != "" || strings.Trim(parsed.Opaque, "/\\") != ""
}

// isRelativePath says whether value is not absolute and holds no `..` segment, as node's
// path.isAbsolute and a split on both separators decide it. windows chooses node's Windows rules.
func isRelativePath(value string, windows bool) bool {
	if isAbsolutePath(value, windows) {
		return false
	}
	for _, segment := range strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == '\\' }) {
		if segment == ".." {
			return false
		}
	}
	return true
}

// isAbsolutePath is node's path.isAbsolute: on Windows a path that starts with a separator, or
// with a drive letter, a colon and a separator; elsewhere a path that starts with a slash.
func isAbsolutePath(value string, windows bool) bool {
	if value == "" {
		return false
	}
	if !windows {
		return value[0] == '/'
	}
	separator := func(b byte) bool { return b == '/' || b == '\\' }
	if separator(value[0]) {
		return true
	}
	letter := (value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')
	return len(value) >= 3 && letter && value[1] == ':' && separator(value[2])
}
