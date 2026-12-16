package cli

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

var flagToken = regexp.MustCompile(`^--?[a-zA-Z]`)

// flagWord is a flag token split at its `=`: `--tab=api` assigns api, `--tab=` the empty text, `--tab` nothing.
type flagWord struct {
	name     string
	assigned orchd.Optional[string]
}

func splitAssignment(token string) flagWord {
	name, assigned, found := strings.Cut(token, "=")
	return flagWord{name: name, assigned: orchd.Maybe(assigned, found)}
}
func FindByNameOrAlias[T any](items []T, name string, itemName func(T) string, itemAliases func(T) []string) *T {
	for i := range items {
		item := &items[i]
		if itemName(*item) == name || slices.Contains(itemAliases(*item), name) {
			return item
		}
	}
	return nil
}

func findFlag(flags []orchd.FlagSpec, name string) *orchd.FlagSpec {
	return FindByNameOrAlias(flags, name, func(flag orchd.FlagSpec) string { return flag.Name }, func(flag orchd.FlagSpec) []string { return flag.Aliases })
}
func findSubcommand(spec orchd.CommandSpec, word string) *orchd.CommandSpec {
	for i := range spec.Subcommands {
		child := &spec.Subcommands[i]
		if child.Name == word || slices.Contains(child.Aliases, word) {
			return child
		}
	}
	return nil
}
func takeValue(flag orchd.FlagSpec, word flagWord, argv []string, index int, spec orchd.CommandSpec, path []string) (string, int, error) {
	if word.assigned.Set {
		return word.assigned.Value, 0, nil
	}
	if index+1 >= len(argv) {
		return "", 0, UsageErrorFor(spec, path, js.TrimEnd(fmt.Sprintf("%s needs a value %s", flag.Name, flag.Placeholder)))
	}
	return argv[index+1], 1, nil
}
func addFlag(flags *ParsedFlags, flag orchd.FlagSpec, word flagWord, argv []string, index int, spec orchd.CommandSpec, path []string) (int, error) {
	arity := string(flag.Arity)
	if arity == "none" {
		if word.assigned.Set {
			return 0, UsageErrorFor(spec, path, flag.Name+" takes no value")
		}
		flags.Switches[flag.Name] = true
		return 0, nil
	}
	if arity == "one" {
		if _, exists := flags.Singles[flag.Name]; exists {
			return 0, UsageErrorFor(spec, path, flag.Name+" takes one value; given twice")
		}
	}
	value, consumed, err := takeValue(flag, word, argv, index, spec, path)
	if err != nil {
		return 0, err
	}
	if arity == "one" {
		flags.Singles[flag.Name] = value
	} else {
		flags.Lists[flag.Name] = append(flags.Lists[flag.Name], value)
	}
	return consumed, nil
}
func addUndeclared(store map[string]UndeclaredFlag, word flagWord, argv []string, index int) int {
	if word.assigned.Set {
		store[word.name] = UndeclaredFlag{Text: word.assigned}
		return 0
	}
	if index+1 < len(argv) && !flagToken.MatchString(argv[index+1]) {
		store[word.name] = UndeclaredFlag{Text: orchd.Some(argv[index+1])}
		return 1
	}
	store[word.name] = UndeclaredFlag{}
	return 0
}
func readFlags(spec orchd.CommandSpec, path []string, declared []orchd.FlagSpec, argv []string) (ParsedFlags, []string, map[string]UndeclaredFlag, error) {
	parsed := ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}, Lists: map[string][]string{}}
	undeclared := map[string]UndeclaredFlag{}
	positional := []string{}
	for index := 0; index < len(argv); index++ {
		token := argv[index]
		if !flagToken.MatchString(token) {
			positional = append(positional, token)
			continue
		}
		word := splitAssignment(token)
		flag := findFlag(declared, word.name)
		if flag != nil {
			consumed, err := addFlag(&parsed, *flag, word, argv, index, spec, path)
			if err != nil {
				return ParsedFlags{}, nil, nil, err
			}
			index += consumed
		} else if spec.OpenFlags.Set && bool(spec.OpenFlags.Value) {
			index += addUndeclared(undeclared, word, argv, index)
		} else {
			return ParsedFlags{}, nil, nil, UsageErrorFor(spec, path, "unknown flag "+word.name)
		}
	}
	return parsed, positional, undeclared, nil
}
func parseAt(spec orchd.CommandSpec, argv []string, globals []orchd.FlagSpec, path []string) (Invocation, error) {
	word := ""
	if len(argv) > 0 {
		word = argv[0]
	}
	if child := findSubcommand(spec, word); child != nil {
		return parseAt(*child, argv[1:], globals, append(path, child.Name))
	}
	declared := append(append([]orchd.FlagSpec{}, spec.Flags...), globals...)
	parsed, positional, undeclared, err := readFlags(spec, path, declared, argv)
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{Command: spec, Path: path, Flags: parsed, Positional: positional, Undeclared: undeclared}, nil
}

// ParseInvocation parses argv against a command spec, routing a leading subcommand word to that child.
func ParseInvocation(spec orchd.CommandSpec, argv []string, globals []orchd.FlagSpec) (Invocation, error) {
	return parseAt(spec, argv, globals, []string{spec.Name})
}
