// How a command line matches a restriction list, and how a locked command wraps in `orch lock`.
// orchd's tool gate rules on each list with these; a harness never matches a command itself.
import { orchEntrypoint, shellQuote } from "../util.ts";
import type { OrchSettings } from "../types/settings.ts";

/** Env var the wrapper exports to its child: the patterns an ancestor already holds. */
export const HELD_LOCKS_ENV = "ORCH_HELD_LOCKS";

/** Words that run the command after them: the command word follows them and their options. */
const WRAPPER_WORDS = new Set(["env", "time", "timeout", "nice", "nohup", "exec", "command", "sudo", "stdbuf", "xargs"]);
/** The options each wrapper takes a value for, so the word after the option is not the command word. */
const WRAPPER_VALUE_FLAGS = new Map<string, readonly string[]>([
  ["sudo", ["-u", "-g"]],
  ["nice", ["-n"]],
  ["env", ["-u"]],
  ["timeout", ["-s", "-k"]],
  ["stdbuf", ["-i", "-o", "-e"]],
  ["xargs", ["-n", "-I", "-P"]],
]);
/** Shell keywords that may come before a command. */
const SHELL_KEYWORDS = new Set(["if", "then", "else", "elif", "do", "while", "until", "!", "{"]);
/** A `timeout` duration: a number with an optional s, m, h or d. */
const DURATION_WORD = /^\d+[smhd]?$/;
/** Programs that run their argument as a command line, compared without case and without a `.exe` suffix. */
const SHELL_RUNNERS = new Set(["sh", "bash", "zsh", "dash", "pwsh", "powershell", "cmd", "wsl"]);
/** The names orch's own CLIs run under, whose `lock --` runs its arguments as a command: the two binaries and the
 *  entry script of the JavaScript build. */
const LOCK_PROGRAMS = new Set(["orch", "orch-go", "orch.js"]);
const ASSIGNMENT_WORD = /^[A-Za-z_][A-Za-z0-9_]*=/;
/** Characters a backslash escapes outside quotes. Before any other, a backslash is literal, so Windows paths keep their separators. */
const ESCAPABLE = " \t\\;&|()<>'\"`$";
/** Characters a backslash escapes inside double quotes. */
const DOUBLE_QUOTE_ESCAPABLE = "$`\"\\\n";

const COMMAND_WORDS = /^[\w@%+=:./-]+(?: [\w@%+=:./-]+)*$/;

/** Whether a pattern is literal command words: no prose, no globs, no placeholders. */
export function isCommandPattern(pattern: string): boolean {
  return COMMAND_WORDS.test(pattern);
}

export const COMMAND_PATTERN_MESSAGE =
  "a locked or gated command is the literal words of the command, like `bun test`: no prose, no `*`, no `<file>`, no parentheses or commas";

interface Heredoc {
  readonly delimiter: string;
  readonly stripTabs: boolean;
}

/** Whether `ch` is one character of `set`. An empty `ch` (past the end of the line) is in no set. */
function among(set: string, ch: string): boolean {
  return ch !== "" && set.includes(ch);
}

/** The text of a command substitution or backtick run that starts at `start`, and the index just past it. */
function substitution(command: string, start: number): { body: string; end: number } {
  if (command.charAt(start) === "`") {
    const close = command.indexOf("`", start + 1);
    if (close === -1) return { body: command.slice(start + 1), end: command.length };
    return { body: command.slice(start + 1, close), end: close + 1 };
  }
  let depth = 0;
  for (let j = start + 1; j < command.length; j++) {
    const c = command.charAt(j);
    if (c === "'" || c === '"') {
      const close = command.indexOf(c, j + 1);
      if (close === -1) break;
      j = close;
    } else if (c === "(") {
      depth++;
    } else if (c === ")") {
      depth--;
      if (depth === 0) return { body: command.slice(start + 2, j), end: j + 1 };
    }
  }
  return { body: command.slice(start + 2), end: command.length };
}

/** The text of a double-quoted run that opens before `start`, and the index just past its closing quote.
 *  A command substitution inside the quotes runs, so its body is scanned into `found`. */
function doubleQuoted(command: string, start: number, found: string[][]): { text: string; end: number } {
  let text = "";
  let j = start;
  while (j < command.length) {
    const c = command.charAt(j);
    if (c === '"') return { text, end: j + 1 };
    if (c === "\\" && among(DOUBLE_QUOTE_ESCAPABLE, command.charAt(j + 1))) {
      text += command.charAt(j + 1);
      j += 2;
    } else if (c === "`" || (c === "$" && command.charAt(j + 1) === "(")) {
      const sub = substitution(command, j);
      scanCommandLine(sub.body, found);
      text += command.slice(j, sub.end);
      j = sub.end;
    } else {
      text += c;
      j++;
    }
  }
  return { text, end: j };
}

/** The index just past a heredoc body that starts at `start` and ends at its delimiter line. */
function heredocBodyEnd(command: string, start: number, doc: Heredoc): number {
  let line = start;
  while (line < command.length) {
    const newline = command.indexOf("\n", line);
    const stop = newline === -1 ? command.length : newline;
    const text = command.slice(line, stop);
    line = stop + 1;
    if ((doc.stripTabs ? text.replace(/^\t+/, "") : text) === doc.delimiter) return line;
  }
  return command.length;
}

/** The index just past the options of a wrapper that starts at `start`. An option that takes a value skips that value too. */
function skipWrapperOptions(words: readonly string[], start: number, wrapper: string): number {
  const valueFlags = WRAPPER_VALUE_FLAGS.get(wrapper) ?? [];
  let durationSeen = false;
  let i = start;
  while (i < words.length) {
    const word = words[i];
    if (word === undefined) break;
    if (word.startsWith("-")) {
      i += valueFlags.includes(word) ? 2 : 1;
      continue;
    }
    if (wrapper === "timeout" && !durationSeen && DURATION_WORD.test(word)) {
      durationSeen = true;
      i++;
      continue;
    }
    break;
  }
  return Math.min(i, words.length);
}

/** The index of the command word: past leading assignments, shell keywords and wrappers with their options. */
function commandStart(words: readonly string[]): number {
  let i = 0;
  while (i < words.length) {
    const word = words[i];
    if (word === undefined) break;
    if (ASSIGNMENT_WORD.test(word) || SHELL_KEYWORDS.has(word)) {
      i++;
      continue;
    }
    if (!WRAPPER_WORDS.has(word)) return i;
    i = skipWrapperOptions(words, i + 1, word);
  }
  return i;
}

/** The program name a runner is matched by: its basename, without a `.exe` suffix, in lower case. */
function runnerName(program: string): string {
  return program.replace(/^.*[\\/]/, "").replace(/\.exe$/i, "").toLowerCase();
}

/** The index of the first word after a runner's leading flags, which start with `-` or `/`. */
function afterRunnerFlags(words: readonly string[]): number {
  let i = 0;
  while (i < words.length && /^[-/]/.test(words[i] ?? "")) i++;
  return i;
}

/** The words `orch lock --` runs: every word after the `--`, or undefined when `cmd` is not a lock. Either CLI
 *  counts, named bare or by path. */
function lockedWords(cmd: readonly string[]): readonly string[] | undefined {
  const [program, verb, dashes] = cmd;
  if (program === undefined || verb !== "lock" || dashes !== "--" || !LOCK_PROGRAMS.has(runnerName(program))) return undefined;
  return cmd.slice(3);
}

/** Records the simple command `words` starts with, and when it runs its arguments as a command, a shell runner
 *  or `orch lock --`, the command they run. A gated command stays gated inside either. */
function addCommand(words: readonly string[], found: string[][]): void {
  const cmd = words.slice(commandStart(words));
  if (cmd.length === 0) return;
  found.push(cmd);
  const program = cmd[0];
  if (program === undefined) return;
  const args = cmd.slice(1);
  const rest = lockedWords(cmd) ?? (SHELL_RUNNERS.has(runnerName(program)) ? args.slice(afterRunnerFlags(args)) : undefined);
  if (rest === undefined) return;
  addCommand(rest, found);
  for (const word of rest) scanCommandLine(word, found);
}

/** Scans a command line into `found`: the command words of each simple command, including those inside
 *  command substitutions and shell runner arguments. Text inside single quotes and a heredoc body is never scanned. */
function scanCommandLine(command: string, found: string[][]): void {
  let words: string[] = [];
  let word = "";
  let inWord = false;
  let target: "none" | "redirect" | "heredoc" = "none";
  let heredocs: Heredoc[] = [];
  let heredocStrip = false;
  let i = 0;

  const addWord = (text: string): void => {
    word += text;
    inWord = true;
  };
  const endWord = (): void => {
    if (!inWord) return;
    if (target === "none") words.push(word);
    else if (target === "heredoc") heredocs.push({ delimiter: word, stripTabs: heredocStrip });
    word = "";
    inWord = false;
    target = "none";
  };
  const endCommand = (): void => {
    endWord();
    addCommand(words, found);
    words = [];
  };

  while (i < command.length) {
    const char = command.charAt(i);
    const next = command.charAt(i + 1);
    if (char === "'") {
      const close = command.indexOf("'", i + 1);
      const stop = close === -1 ? command.length : close;
      addWord(command.slice(i + 1, stop));
      i = stop + 1;
    } else if (char === '"') {
      const quoted = doubleQuoted(command, i + 1, found);
      addWord(quoted.text);
      i = quoted.end;
    } else if (char === "`" || (char === "$" && next === "(")) {
      const sub = substitution(command, i);
      scanCommandLine(sub.body, found);
      addWord(command.slice(i, sub.end));
      i = sub.end;
    } else if (char === "\\") {
      if (next === "\n") {
        i += 2;
      } else if (among(ESCAPABLE, next)) {
        addWord(next);
        i += 2;
      } else {
        addWord(char);
        i++;
      }
    } else if (char === "#" && !inWord) {
      const newline = command.indexOf("\n", i);
      i = newline === -1 ? command.length : newline;
    } else if (char === " " || char === "\t") {
      endWord();
      i++;
    } else if (char === "<" || char === ">" || (char === "&" && next === ">")) {
      if (inWord && /^\d+$/.test(word)) {
        word = "";
        inWord = false;
      }
      endWord();
      if (char === "&") i++;
      const op = command.charAt(i);
      if (op === "<" && command.charAt(i + 1) === "<" && command.charAt(i + 2) === "<") {
        i += 3;
        target = "redirect";
      } else if (op === "<" && command.charAt(i + 1) === "<") {
        i += 2;
        heredocStrip = command.charAt(i) === "-";
        if (heredocStrip) i++;
        target = "heredoc";
      } else {
        i++;
        if (among(">|&", command.charAt(i))) i++;
        target = "redirect";
      }
    } else if (char === "|" || char === "&") {
      endWord();
      endCommand();
      i += next === char ? 2 : 1;
    } else if (char === ";" || char === "(" || char === ")") {
      endWord();
      endCommand();
      i++;
    } else if (char === "\n") {
      endWord();
      endCommand();
      i++;
      for (const doc of heredocs) i = heredocBodyEnd(command, i, doc);
      heredocs = [];
    } else {
      addWord(char);
      i++;
    }
  }
  endCommand();
}

/** The command words of every simple command in a command line, including those inside `$( )`, backticks and shell runners. */
function commandWordLists(command: string): string[][] {
  const found: string[][] = [];
  scanCommandLine(command, found);
  return found;
}

/** Whether a simple command's words begin with the pattern's words, or equal them when `exact`. The program may be
 *  named by its full path, so `/mnt/c/Windows/System32/OpenSSH/ssh.exe prod` matches `ssh.exe`. */
function startsWithPattern(words: readonly string[], pattern: string, exact: boolean): boolean {
  const wanted = pattern.trim().split(/\s+/);
  if (wanted.length > words.length || (exact && wanted.length !== words.length)) return false;
  return wanted.every((name, index) => {
    const word = words[index];
    if (word === undefined) return false;
    return index === 0 ? word === name || word.replace(/^.*[\\/]/, "") === name : word === name;
  });
}

/** The first pattern the command line runs with no arguments of its own; redirects and pipes may follow. */
export function wholeCommandMatch(command: string, patterns: readonly string[]): string | undefined {
  const commands = commandWordLists(command);
  return patterns.find((pattern) => pattern.trim() !== "" && commands.some((words) => startsWithPattern(words, pattern, true)));
}

/** Every pattern a simple command of the command line starts with: its command words, not its text. */
export function matchedPatterns(command: string, patterns: readonly string[]): string[] {
  const commands = commandWordLists(command);
  return patterns.filter((pattern) => pattern.trim() !== "" && commands.some((words) => startsWithPattern(words, pattern, false)));
}

/** Every pattern orch looks at: locked, gated and denied. A command that matches none runs as it is. */
export function gatedPatterns(settings: Pick<OrchSettings, "locked_commands" | "gated_commands" | "denied_commands">): string[] {
  return [...settings.locked_commands.commands, ...settings.gated_commands, ...settings.denied_commands.commands];
}

/** A command the caller already runs under a lock, through either CLI: `orch lock --` or `orch-go lock --`. */
const ASKED_LOCK = /^\s*orch(?:-go)?\s+lock\s+--\s/;

/** The command line that runs `command` under the lock, or undefined when nothing matches. */
export function lockedCommandLine(command: string, patterns: readonly string[]): string | undefined {
  const entrypoint = shellQuote(orchEntrypoint());
  if (command.startsWith(`${entrypoint} lock -- `) || ASKED_LOCK.test(command)) return undefined;
  if (matchedPatterns(command, patterns).length === 0) return undefined;
  return `${entrypoint} lock -- ${shellQuote(command)}`;
}

/** The patterns an ancestor `orch lock` holds, read from the env it exported. */
export function heldPatterns(env: NodeJS.ProcessEnv): string[] {
  return (env[HELD_LOCKS_ENV] ?? "").split("\n").filter(Boolean);
}
