package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

var flagToken = regexp.MustCompile(`^--?[a-zA-Z]`)

func isFlagToken(token string) bool { return flagToken.MatchString(token) }
func splitAssignment(token string) (string, *string) {
	index := strings.IndexByte(token, '=')
	if index < 0 {
		return token, nil
	}
	assigned := token[index+1:]
	return token[:index], &assigned
}
func FindByNameOrAlias[T any](items []T, name string, itemName func(T) string, itemAliases func(T) *[]string) *T {
	for i := range items {
		item := &items[i]
		if itemName(*item) == name {
			return item
		}
		if aliases := itemAliases(*item); aliases != nil {
			for _, alias := range *aliases {
				if alias == name {
					return item
				}
			}
		}
	}
	return nil
}

func findFlag(flags []orchd.FlagSpec, name string) *orchd.FlagSpec {
	return FindByNameOrAlias(flags, name, func(flag orchd.FlagSpec) string { return flag.Name }, func(flag orchd.FlagSpec) *[]string { return flag.Aliases })
}
func findSubcommand(spec orchd.CommandSpec, word *string) *orchd.CommandSpec {
	if word == nil || spec.Subcommands == nil {
		return nil
	}
	for i := range *spec.Subcommands {
		child := &(*spec.Subcommands)[i]
		if child.Name == *word {
			return child
		}
		if child.Aliases != nil {
			for _, alias := range *child.Aliases {
				if alias == *word {
					return child
				}
			}
		}
	}
	return nil
}
func takeValue(flag orchd.FlagSpec, assigned *string, argv []string, index int, spec orchd.CommandSpec, path []string) (string, int, error) {
	if assigned != nil {
		return *assigned, 0, nil
	}
	if index+1 >= len(argv) {
		return "", 0, UsageErrorFor(spec, path, ptrString(js.TrimEnd(fmt.Sprintf("%s needs a value %s", flag.Name, ptr(flag.Placeholder)))))
	}
	return argv[index+1], 1, nil
}
func ptrString(value string) *string { return &value }
func addFlag(flags *ParsedFlags, flag orchd.FlagSpec, assigned *string, argv []string, index int, spec orchd.CommandSpec, path []string) (int, error) {
	arity := string(flag.Arity)
	if arity == "none" {
		if assigned != nil {
			return 0, UsageErrorFor(spec, path, ptrString(flag.Name+" takes no value"))
		}
		flags.Switches[flag.Name] = true
		return 0, nil
	}
	if arity == "one" {
		if _, exists := flags.Singles[flag.Name]; exists {
			return 0, UsageErrorFor(spec, path, ptrString(flag.Name+" takes one value; given twice"))
		}
	}
	value, consumed, err := takeValue(flag, assigned, argv, index, spec, path)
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
func addUndeclared(store map[string]UndeclaredFlag, name string, assigned *string, argv []string, index int) int {
	if assigned != nil {
		store[name] = UndeclaredFlag{Text: assigned}
		return 0
	}
	if index+1 < len(argv) && !isFlagToken(argv[index+1]) {
		store[name] = UndeclaredFlag{Text: &argv[index+1]}
		return 1
	}
	store[name] = UndeclaredFlag{}
	return 0
}
func readFlags(spec orchd.CommandSpec, path []string, declared []orchd.FlagSpec, argv []string) (ParsedFlags, []string, map[string]UndeclaredFlag, error) {
	parsed := ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}, Lists: map[string][]string{}}
	undeclared := map[string]UndeclaredFlag{}
	positional := []string{}
	for index := 0; index < len(argv); index++ {
		token := argv[index]
		if !isFlagToken(token) {
			positional = append(positional, token)
			continue
		}
		name, assigned := splitAssignment(token)
		flag := findFlag(declared, name)
		if flag != nil {
			consumed, err := addFlag(&parsed, *flag, assigned, argv, index, spec, path)
			if err != nil {
				return ParsedFlags{}, nil, nil, err
			}
			index += consumed
		} else if spec.OpenFlags != nil && bool(*spec.OpenFlags) {
			index += addUndeclared(undeclared, name, assigned, argv, index)
		} else {
			return ParsedFlags{}, nil, nil, UsageErrorFor(spec, path, ptrString("unknown flag "+name))
		}
	}
	return parsed, positional, undeclared, nil
}
func parseAt(spec orchd.CommandSpec, argv []string, globals []orchd.FlagSpec, path []string) (Invocation, error) {
	var word *string
	if len(argv) > 0 {
		word = &argv[0]
	}
	if child := findSubcommand(spec, word); child != nil {
		return parseAt(*child, argv[1:], globals, append(path, child.Name))
	}
	flags := []orchd.FlagSpec{}
	if spec.Flags != nil {
		flags = append(flags, (spec.Flags)...)
	}
	declared := append(flags, globals...)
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
