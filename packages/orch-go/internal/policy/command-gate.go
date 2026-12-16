package policy

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// HeldLocksEnv is the env var the wrapper exports to its child: the patterns an ancestor already holds.
const HeldLocksEnv = orchd.EnvHeldLocks

// CommandPatternMessage explains the literal words accepted as a locked or gated command.
const CommandPatternMessage = "a locked or gated command is the literal words of the command, like `bun test`: no prose, no `*`, no `<file>`, no parentheses or commas"

// CommandWords matches a pattern made only of literal command words.
var CommandWords = regexp.MustCompile(`^[\w@%+=:./-]+(?: [\w@%+=:./-]+)*$`)

// askedLock is a command the caller already runs under a lock, through either CLI: `orch lock --` or
// `orch-go lock --`.
var askedLock = regexp.MustCompile(`^[` + js.SpaceClass + `]*orch(?:-go)?[` + js.SpaceClass + `]+lock[` + js.SpaceClass + `]+--[` + js.SpaceClass + `]`)

// fdNumber matches a redirect's file descriptor number, which is not a command word.
var fdNumber = regexp.MustCompile(`^\d+$`)

// timeoutDuration matches a `timeout` duration: a number with an optional s, m, h or d.
var timeoutDuration = regexp.MustCompile(`^\d+[smhd]?$`)

// assignmentWord matches a leading environment assignment, NAME=value.
var assignmentWord = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// wrapperWords run the command after them: the command word follows them and their options.
var wrapperWords = map[string]bool{"env": true, "time": true, "timeout": true, "nice": true, "nohup": true, "exec": true, "command": true, "sudo": true, "stdbuf": true, "xargs": true}

// wrapperValueFlags are the options each wrapper takes a value for, so the word after the option is not the command word.
var wrapperValueFlags = map[string][]string{
	"sudo":    {"-u", "-g"},
	"nice":    {"-n"},
	"env":     {"-u"},
	"timeout": {"-s", "-k"},
	"stdbuf":  {"-i", "-o", "-e"},
	"xargs":   {"-n", "-I", "-P"},
}

// shellKeywords are shell keywords that may come before a command.
var shellKeywords = map[string]bool{"if": true, "then": true, "else": true, "elif": true, "do": true, "while": true, "until": true, "!": true, "{": true}

// shellRunners are programs that run their argument as a command line, matched without case and without a `.exe` suffix.
var shellRunners = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "pwsh": true, "powershell": true, "cmd": true, "wsl": true}

// lockPrograms are the names orch's own CLIs run under, whose `lock --` runs its arguments as a command: the two
// binaries and the entry script of the JavaScript build.
var lockPrograms = map[string]bool{"orch": true, "orch-go": true, "orch.js": true}

// shellEscapable is the set a backslash escapes outside quotes. Before any other, a backslash is literal, so Windows paths keep their separators.
const shellEscapable = " \t\\;&|()<>'\"`$"

// doubleQuoteEscapable is the set a backslash escapes inside double quotes.
const doubleQuoteEscapable = "$`\"\\\n"

// heredoc is a heredoc whose body follows the line its operator is on.
type heredoc struct {
	delimiter string
	stripTabs bool
}

// WholeCommandMatch returns the first pattern the command line runs with no arguments of its own; redirects and pipes may follow.
func WholeCommandMatch(command string, patterns []string) *string {
	commands := commandWordLists(command)
	for _, pattern := range patterns {
		if js.Trim(pattern) == "" {
			continue
		}
		for _, words := range commands {
			if startsWithPattern(words, pattern, true) {
				return &pattern
			}
		}
	}
	return nil
}

// MatchedPatterns returns every pattern a simple command of the command line starts with: its command words, not its text.
func MatchedPatterns(command string, patterns []string) []string {
	commands := commandWordLists(command)
	matched := []string{}
	for _, pattern := range patterns {
		if js.Trim(pattern) == "" {
			continue
		}
		for _, words := range commands {
			if startsWithPattern(words, pattern, false) {
				matched = append(matched, pattern)
				break
			}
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
	binary, err := util.Sibling(util.BinaryOrch)
	if err != nil {
		return nil, err
	}
	entrypoint := util.ShellQuote(binary)
	if strings.HasPrefix(command, entrypoint+" lock -- ") || askedLock.MatchString(command) {
		return nil, nil
	}
	if len(MatchedPatterns(command, patterns)) == 0 {
		return nil, nil
	}
	line := entrypoint + " lock -- " + util.ShellQuote(command)
	return &line, nil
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

// at returns the byte at index i, or zero past the end of the command line.
func at(command string, i int) byte {
	if i < len(command) {
		return command[i]
	}
	return 0
}

// among reports whether c is one byte of set. A zero byte, past the end of the line, is in no set.
func among(set string, c byte) bool {
	return c != 0 && strings.IndexByte(set, c) >= 0
}

// substitution returns the body and the index just past the command substitution or backtick run that starts at start.
func substitution(command string, start int) (string, int) {
	if command[start] == '`' {
		close := strings.IndexByte(command[start+1:], '`')
		if close == -1 {
			return command[start+1:], len(command)
		}
		return command[start+1 : start+1+close], start + 1 + close + 1
	}
	depth := 0
	for j := start + 1; j < len(command); j++ {
		switch c := command[j]; c {
		case '\'', '"':
			close := strings.IndexByte(command[j+1:], c)
			if close == -1 {
				return command[start+2:], len(command)
			}
			j += close + 1
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return command[start+2 : j], j + 1
			}
		}
	}
	return command[start+2:], len(command)
}

// doubleQuoted returns the text of a double-quoted run that opens before start, and the index just past its closing quote.
// A command substitution inside the quotes runs, so its body is scanned into found.
func doubleQuoted(command string, start int, found *[][]string) (string, int) {
	var text strings.Builder
	j := start
	for j < len(command) {
		c := command[j]
		switch {
		case c == '"':
			return text.String(), j + 1
		case c == '\\' && among(doubleQuoteEscapable, at(command, j+1)):
			text.WriteByte(command[j+1])
			j += 2
		case c == '`' || (c == '$' && at(command, j+1) == '('):
			body, end := substitution(command, j)
			scanCommandLine(body, found)
			text.WriteString(command[j:end])
			j = end
		default:
			text.WriteByte(c)
			j++
		}
	}
	return text.String(), j
}

// heredocBodyEnd returns the index just past a heredoc body that starts at start and ends at its delimiter line.
func heredocBodyEnd(command string, start int, doc heredoc) int {
	line := start
	for line < len(command) {
		stop := len(command)
		if newline := strings.IndexByte(command[line:], '\n'); newline != -1 {
			stop = line + newline
		}
		text := command[line:stop]
		line = stop + 1
		if doc.stripTabs {
			text = strings.TrimLeft(text, "\t")
		}
		if text == doc.delimiter {
			return line
		}
	}
	return len(command)
}

// skipWrapperOptions returns the index just past the options of a wrapper that starts at start. An option that takes
// a value skips that value too.
func skipWrapperOptions(words []string, start int, wrapper string) int {
	valueFlags := wrapperValueFlags[wrapper]
	durationSeen := false
	i := start
	for i < len(words) {
		word := words[i]
		if strings.HasPrefix(word, "-") {
			if slices.Contains(valueFlags, word) {
				i += 2
			} else {
				i++
			}
			continue
		}
		if wrapper == "timeout" && !durationSeen && timeoutDuration.MatchString(word) {
			durationSeen = true
			i++
			continue
		}
		break
	}
	if i > len(words) {
		return len(words)
	}
	return i
}

// commandStart returns the index of the command word: past leading assignments, shell keywords and wrappers with their options.
func commandStart(words []string) int {
	i := 0
	for i < len(words) {
		word := words[i]
		if assignmentWord.MatchString(word) || shellKeywords[word] {
			i++
			continue
		}
		if !wrapperWords[word] {
			return i
		}
		i = skipWrapperOptions(words, i+1, word)
	}
	return i
}

// runnerName returns the program name a runner is matched by: its basename, without a `.exe` suffix, in lower case.
func runnerName(program string) string {
	base := program[strings.LastIndexAny(program, `/\`)+1:]
	return strings.TrimSuffix(strings.ToLower(base), ".exe")
}

// afterRunnerFlags returns the index of the first word after a runner's leading flags, which start with `-` or `/`.
func afterRunnerFlags(words []string) int {
	i := 0
	for i < len(words) && (strings.HasPrefix(words[i], "-") || strings.HasPrefix(words[i], "/")) {
		i++
	}
	return i
}

// lockedWords returns the words `orch lock --` runs: every word after the `--`. ok is false when cmd is not a
// lock. Either CLI counts, named bare or by path.
func lockedWords(cmd []string) (rest []string, ok bool) {
	if len(cmd) < 3 || cmd[1] != "lock" || cmd[2] != "--" || !lockPrograms[runnerName(cmd[0])] {
		return nil, false
	}
	return cmd[3:], true
}

// addCommand records the simple command words starts with, and when it runs its arguments as a command, a shell
// runner or `orch lock --`, the command they run. A gated command stays gated inside either.
func addCommand(words []string, found *[][]string) {
	cmd := words[commandStart(words):]
	if len(cmd) == 0 {
		return
	}
	*found = append(*found, cmd)
	rest, locked := lockedWords(cmd)
	if !locked {
		if !shellRunners[runnerName(cmd[0])] {
			return
		}
		args := cmd[1:]
		rest = args[afterRunnerFlags(args):]
	}
	addCommand(rest, found)
	for _, word := range rest {
		scanCommandLine(word, found)
	}
}

// shellScan holds the state of scanCommandLine while it reads one command line.
type shellScan struct {
	command   string
	pos       int
	words     []string
	word      string
	inWord    bool
	target    string // "" for a command word, "redirect" for a redirect target, "heredoc" for a heredoc delimiter
	heredocs  []heredoc
	stripTabs bool
	found     *[][]string
}

func (s *shellScan) addWord(text string) {
	s.word += text
	s.inWord = true
}

func (s *shellScan) endWord() {
	if !s.inWord {
		return
	}
	switch s.target {
	case "":
		s.words = append(s.words, s.word)
	case "heredoc":
		s.heredocs = append(s.heredocs, heredoc{delimiter: s.word, stripTabs: s.stripTabs})
	}
	s.word, s.inWord, s.target = "", false, ""
}

func (s *shellScan) endCommand() {
	s.endWord()
	addCommand(s.words, s.found)
	s.words = nil
}

// scanCommandLine scans a command line into found: the command words of each simple command, including those inside
// command substitutions and shell runner arguments. Text inside single quotes and a heredoc body is never scanned.
func scanCommandLine(command string, found *[][]string) {
	s := &shellScan{command: command, found: found}
	for s.pos < len(command) {
		s.step()
	}
	s.endCommand()
}

// step scans the token that starts at pos and moves past it.
func (s *shellScan) step() {
	c := s.command[s.pos]
	next := at(s.command, s.pos+1)
	switch {
	case c == '\'':
		s.singleQuoted()
	case c == '"':
		text, end := doubleQuoted(s.command, s.pos+1, s.found)
		s.addWord(text)
		s.pos = end
	case startsSubstitution(c, next):
		body, end := substitution(s.command, s.pos)
		scanCommandLine(body, s.found)
		s.addWord(s.command[s.pos:end])
		s.pos = end
	case c == '\\':
		s.escaped(next)
	case c == '#' && !s.inWord:
		s.comment()
	case c == ' ' || c == '\t':
		s.endWord()
		s.pos++
	case startsRedirect(c, next):
		s.redirect(c)
	default:
		s.punctuate(c, next)
	}
}

// startsSubstitution reports whether a backquote or a $( opens a command substitution.
func startsSubstitution(c, next byte) bool {
	return c == '`' || (c == '$' && next == '(')
}

// startsRedirect reports whether c opens a redirection operator.
func startsRedirect(c, next byte) bool {
	return c == '<' || c == '>' || (c == '&' && next == '>')
}

// singleQuoted adds the text up to the closing single quote as a word, unscanned.
func (s *shellScan) singleQuoted() {
	stop := len(s.command)
	if close := strings.IndexByte(s.command[s.pos+1:], '\''); close != -1 {
		stop = s.pos + 1 + close
	}
	s.addWord(s.command[s.pos+1 : stop])
	s.pos = stop + 1
}

// escaped reads a backslash: a line continuation, an escaped character, or a literal backslash.
func (s *shellScan) escaped(next byte) {
	switch {
	case next == '\n':
		s.pos += 2
	case among(shellEscapable, next):
		s.addWord(s.command[s.pos+1 : s.pos+2])
		s.pos += 2
	default:
		s.addWord(s.command[s.pos : s.pos+1])
		s.pos++
	}
}

// comment skips to the end of the line.
func (s *shellScan) comment() {
	if newline := strings.IndexByte(s.command[s.pos:], '\n'); newline == -1 {
		s.pos = len(s.command)
	} else {
		s.pos += newline
	}
}

// redirect reads a redirection operator, dropping a file descriptor number before it, and marks the
// next word as its target.
func (s *shellScan) redirect(c byte) {
	if s.inWord && fdNumber.MatchString(s.word) {
		s.word, s.inWord = "", false
	}
	s.endWord()
	if c == '&' {
		s.pos++
	}
	op := at(s.command, s.pos)
	switch {
	case op == '<' && at(s.command, s.pos+1) == '<' && at(s.command, s.pos+2) == '<':
		s.pos += 3
		s.target = "redirect"
	case op == '<' && at(s.command, s.pos+1) == '<':
		s.pos += 2
		s.stripTabs = at(s.command, s.pos) == '-'
		if s.stripTabs {
			s.pos++
		}
		s.target = "heredoc"
	default:
		s.pos++
		if among(">|&", at(s.command, s.pos)) {
			s.pos++
		}
		s.target = "redirect"
	}
}

// punctuate reads a command separator, a newline that ends pending heredocs, or a plain character.
func (s *shellScan) punctuate(c, next byte) {
	switch {
	case c == '|' || c == '&':
		s.endWord()
		s.endCommand()
		if next == c {
			s.pos += 2
		} else {
			s.pos++
		}
	case c == ';' || c == '(' || c == ')':
		s.endWord()
		s.endCommand()
		s.pos++
	case c == '\n':
		s.endWord()
		s.endCommand()
		s.pos++
		for _, doc := range s.heredocs {
			s.pos = heredocBodyEnd(s.command, s.pos, doc)
		}
		s.heredocs = nil
	default:
		s.addWord(s.command[s.pos : s.pos+1])
		s.pos++
	}
}

// commandWordLists returns the command words of every simple command in a command line, including those inside
// command substitutions and shell runners.
func commandWordLists(command string) [][]string {
	var found [][]string
	scanCommandLine(command, &found)
	return found
}

// startsWithPattern reports whether a simple command's words begin with the pattern's words, or equal them when exact.
// The program may be named by its full path, so `/mnt/c/Windows/System32/OpenSSH/ssh.exe prod` matches `ssh.exe`.
func startsWithPattern(words []string, pattern string, exact bool) bool {
	wanted := js.Fields(pattern)
	if len(wanted) > len(words) || (exact && len(wanted) != len(words)) {
		return false
	}
	for index, name := range wanted {
		word := words[index]
		if index == 0 {
			base := word[strings.LastIndexAny(word, `/\`)+1:]
			if word != name && base != name {
				return false
			}
		} else if word != name {
			return false
		}
	}
	return true
}
