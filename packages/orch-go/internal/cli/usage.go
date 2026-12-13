package cli

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func ptr[T any](value *T) T {
	if value == nil {
		var zero T
		return zero
	}
	return *value
}
func commandArgs(spec orchd.CommandSpec) string {
	if spec.Args != nil {
		return *spec.Args
	}
	if spec.Subcommands == nil {
		return ""
	}
	names := make([]string, len(*spec.Subcommands))
	for i, child := range *spec.Subcommands {
		names[i] = child.Name
	}
	return "<" + strings.Join(names, "|") + ">"
}

// FlagUsage formats one flag's optional usage spelling.
func FlagUsage(flag orchd.FlagSpec) string {
	if flag.Arity == orchd.FlagArity("none") {
		return "[" + flag.Name + "]"
	}
	shown := "[" + flag.Name + " " + ptr(flag.Placeholder) + "]"
	if flag.Arity == orchd.FlagArity("many") {
		return shown + "..."
	}
	return shown
}

// Synopsis renders command words and positional grammar without optional flags.
func Synopsis(spec orchd.CommandSpec, path []string) string {
	words := append([]string{"orch"}, path...)
	args := commandArgs(spec)
	if args != "" {
		words = append(words, args)
	}
	return strings.Join(words, " ")
}
func namedInArgs(args string, flag orchd.FlagSpec) bool {
	for start := 0; start < len(args); {
		at := strings.Index(args[start:], flag.Name)
		if at < 0 {
			return false
		}
		at += start
		end := at + len(flag.Name)
		left := at == 0 || strings.ContainsRune(" \t\r\n[|", rune(args[at-1]))
		right := end == len(args) || strings.ContainsRune(" \t\r\n]|=", rune(args[end]))
		if left && right {
			return true
		}
		start = at + 1
	}
	return false
}

// UnnamedFlags returns declared flags not already named in the positional grammar.
func UnnamedFlags(spec orchd.CommandSpec) []orchd.FlagSpec {
	if spec.Flags == nil {
		return []orchd.FlagSpec{}
	}
	args := commandArgs(spec)
	out := make([]orchd.FlagSpec, 0)
	for _, flag := range *spec.Flags {
		if !namedInArgs(args, flag) {
			out = append(out, flag)
		}
	}
	return out
}

// UsageLine renders the synopsis and every declared flag it does not already name.
func UsageLine(spec orchd.CommandSpec, path []string) string {
	words := []string{Synopsis(spec, path)}
	for _, flag := range UnnamedFlags(spec) {
		words = append(words, FlagUsage(flag))
	}
	return strings.Join(words, " ")
}

// UsageErrorFor formats the refusal for a malformed invocation.
func UsageErrorFor(spec orchd.CommandSpec, path []string, reason *string) UsageError {
	usage := "usage: " + UsageLine(spec, path)
	if reason == nil {
		return UsageError{Message: usage}
	}
	return UsageError{Message: *reason + "\n" + usage}
}
