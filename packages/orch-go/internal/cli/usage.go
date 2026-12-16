package cli

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func commandArgs(spec orchd.CommandSpec) string {
	if spec.Args != "" {
		return spec.Args
	}
	if len(spec.Subcommands) == 0 {
		return ""
	}
	names := make([]string, len(spec.Subcommands))
	for i, child := range spec.Subcommands {
		names[i] = child.Name
	}
	return "<" + strings.Join(names, "|") + ">"
}

// flagUsage formats one flag's optional usage spelling.
func flagUsage(flag orchd.FlagSpec) string {
	if flag.Arity == orchd.FlagArity("none") {
		return "[" + flag.Name + "]"
	}
	shown := "[" + flag.Name + " " + flag.Placeholder + "]"
	if flag.Arity == orchd.FlagArity("many") {
		return shown + "..."
	}
	return shown
}

// synopsis renders command words and positional grammar without optional flags.
func synopsis(spec orchd.CommandSpec, path []string) string {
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

// unnamedFlags returns declared flags not already named in the positional grammar.
func unnamedFlags(spec orchd.CommandSpec) []orchd.FlagSpec {
	args := commandArgs(spec)
	out := make([]orchd.FlagSpec, 0)
	for _, flag := range spec.Flags {
		if !namedInArgs(args, flag) {
			out = append(out, flag)
		}
	}
	return out
}

// usageLine renders the synopsis and every declared flag it does not already name.
func usageLine(spec orchd.CommandSpec, path []string) string {
	words := []string{synopsis(spec, path)}
	for _, flag := range unnamedFlags(spec) {
		words = append(words, flagUsage(flag))
	}
	return strings.Join(words, " ")
}

// UsageErrorFor formats the refusal for a malformed invocation.
func UsageErrorFor(spec orchd.CommandSpec, path []string, reason string) usageError {
	usage := "usage: " + usageLine(spec, path)
	if reason == "" {
		return usageError{Message: usage}
	}
	return usageError{Message: reason + "\n" + usage}
}
