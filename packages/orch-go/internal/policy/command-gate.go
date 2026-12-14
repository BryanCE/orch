package policy

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// HeldLocksEnv is the env var the wrapper exports to its child: the patterns an ancestor already holds.
const HeldLocksEnv = "ORCH_HELD_LOCKS"

// CommandPatternMessage explains the literal words accepted as a locked or gated command.
const CommandPatternMessage = "a locked or gated command is the literal words of the command, like `bun test`: no prose, no `*`, no `<file>`, no parentheses or commas"

var commandWords = regexp.MustCompile(`^[\w@%+=:./-]+(?: [\w@%+=:./-]+)*$`)

// askedLock is a command the caller already runs under a lock, through either CLI: `orch lock --` or
// `orch-go lock --`.
var askedLock = regexp.MustCompile(`^\s*orch(?:-go)?\s+lock\s+--\s`)
var endingBoundary = regexp.MustCompile(`^[\s;&|(){}'"` + "`" + `]`)

func patternWords(pattern string) string {
	words := strings.Fields(strings.TrimSpace(pattern))
	for index, word := range words {
		var escaped strings.Builder
		for _, char := range word {
			if strings.ContainsRune(`.+*?()|[]{}^$\\`, char) {
				escaped.WriteRune('\\')
			}
			escaped.WriteRune(char)
		}
		words[index] = escaped.String()
	}
	return strings.Join(words, `\s+`)
}

func patternRegex(pattern string) *regexp.Regexp {
	start := `[\s;&|(){}'"` + "`" + `/\\]`
	return regexp.MustCompile(`(?:^|` + start + `)` + patternWords(pattern))
}

func wholeCommandRegex(pattern string) *regexp.Regexp {
	start := `(?:^|[;&|({'"` + "`" + `])\s*`
	redirects := `(?:\s+\d*[<>]{1,2}&?\S*)*`
	end := `\s*(?:$|[;&|)}'"` + "`" + `])`
	return regexp.MustCompile(start + patternWords(pattern) + redirects + end)
}

func patternMatches(pattern, command string) bool {
	for _, indexes := range patternRegex(pattern).FindAllStringIndex(command, -1) {
		if indexes[1] == len(command) || endingBoundary.MatchString(command[indexes[1]:]) {
			return true
		}
	}
	return false
}

// WholeCommandMatch returns the first pattern the command line runs with no arguments of its own; redirects and pipes may follow.
func WholeCommandMatch(command string, patterns []string) *string {
	for _, pattern := range patterns {
		if strings.TrimSpace(pattern) != "" && wholeCommandRegex(pattern).MatchString(command) {
			return &pattern
		}
	}
	return nil
}

// IsCommandPattern reports whether a pattern is literal command words: no prose, no globs, no placeholders.
func IsCommandPattern(pattern string) bool { return commandWords.MatchString(pattern) }

// MatchedPatterns returns every pattern the command line runs: whole words anywhere, after separators, or inside quotes.
func MatchedPatterns(command string, patterns []string) []string {
	matched := []string{}
	for _, pattern := range patterns {
		if strings.TrimSpace(pattern) != "" && patternMatches(pattern, command) {
			matched = append(matched, pattern)
		}
	}
	return matched
}

// GatedPatterns returns every pattern orch looks at: locked, gated and denied.
func GatedPatterns(settings types.OrchSettings) []string {
	patterns := append([]string{}, settings.LockedCommands.Commands...)
	patterns = append(patterns, settings.GatedCommands...)
	return append(patterns, settings.DeniedCommands.Commands...)
}

// LockedCommandLine returns the command line that runs command under the lock, or nil when nothing matches.
func LockedCommandLine(command string, patterns []string) (*string, error) {
	root, err := locateRoot()
	if err != nil {
		return nil, err
	}
	entrypoint := util.ShellQuote(util.OrchEntrypoint(root))
	if strings.HasPrefix(command, entrypoint+" lock -- ") || askedLock.MatchString(command) {
		return nil, nil
	}
	if len(MatchedPatterns(command, patterns)) == 0 {
		return nil, nil
	}
	line := entrypoint + " lock -- " + util.ShellQuote(command)
	return &line, nil
}

// locateRoot finds the installed orch package: the one above this source file, else the one the `orch`
// on PATH belongs to. It is a variable so a test can name the package a Go source tree has no copy of.
var locateRoot = func() (string, error) {
	_, file, _, _ := runtime.Caller(0)
	if root := util.OrchRootAbove(file); root != "" {
		return root, nil
	}
	if bin := util.BinaryPath(os.Getenv, "orch", runtime.GOOS); bin != "" {
		if real, err := filepath.EvalSymlinks(bin); err == nil {
			if root := util.OrchRootAbove(real); root != "" {
				return root, nil
			}
		}
	}
	return util.PackageRoot(file)
}

// HeldPatterns returns the patterns an ancestor orch lock holds, read from the env it exported.
func HeldPatterns(env map[string]string) []string {
	values := strings.Split(env[HeldLocksEnv], "\n")
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
