# Package `internal/js`: what JavaScript gives the TypeScript orch for free

The TypeScript orch gets number printing, `trim`, `\s`, `Number.MAX_SAFE_INTEGER` and
`JSON.stringify` from the language. The Go port must return the same values, and it has one place
that knows how: package `js` at `packages/orch-go/internal/js/`. It imports no other internal
package, so every package may import it.

No other Go package states one of these facts. A second copy is a defect: a private constant
`1<<53 - 1`, a private `isJSSpace`, a `strings.TrimSpace` standing in for `trim()`, a `%g` or
`strconv.FormatFloat` standing in for `String(n)`.

## The API. Use exactly these names.

```go
package js

// MaxSafeInteger is Number.MAX_SAFE_INTEGER: the largest integer a JavaScript number holds exactly.
const MaxSafeInteger = 1<<53 - 1

// IsSafeInteger is Number.isSafeInteger(value).
func IsInteger(value float64) bool
func IsSafeInteger(value float64) bool

// IsSpace reports whether r is one of the characters String.prototype.trim removes and the
// regular expression \s matches: ECMAScript's WhiteSpace and LineTerminator.
func IsSpace(r rune) bool

// Trim, TrimStart and TrimEnd are String.prototype.trim, trimStart and trimEnd.
func Trim(text string) string
func TrimStart(text string) string
func TrimEnd(text string) string

// Fields is text.trim().split(/\s+/) for a text that is not blank, and no fields for a blank one.
func Fields(text string) []string

// Number is String(value) for a JavaScript number: "1000000", "1e+21", "0.1", "NaN", "Infinity".
func Number(value float64) string

// Quote is JSON.stringify(text) for a string: the quoted text with JavaScript's escapes.
func Quote(text string) string

// ArrayIndex is the array index a property key names, as ECMAScript defines one: a canonical
// decimal integer from 0 to 2^32-2. ok is false for any other key.
func ArrayIndex(key string) (index uint32, ok bool)
var SpaceClass string // the body of a regular-expression class for JavaScript's \s
```

The character set of `IsSpace`: U+0009 to U+000D, U+0020, U+00A0, U+1680, U+2000 to U+200A,
U+2028, U+2029, U+202F, U+205F, U+3000, U+FEFF. U+0085 is not in it.

## When you replace a call site

1. Open the TypeScript the Go code ports. Find the pair in `packages/orch-go/parity.tsv` by the Go
   file's path. See what the TypeScript does at that spot.
2. `trim()`, `trimEnd()`, `trimStart()`, `/\s/`, `split(/\s+/)`: use the matching `js` function.
   If the Go used a different set than JavaScript does, the Go was wrong: use `js` and say so in
   your report.
3. `String(n)`, a template string holding a number, `n.toString()`: `js.Number`.
4. `Number.isInteger`: `js.IsInteger`, in place of a hand check with `math.Trunc`, `math.IsNaN` and
   `math.IsInf`. `Number.isSafeInteger`, `Number.MAX_SAFE_INTEGER`, a zod `.int()` on a number that must be
   exact: `js.IsSafeInteger` or `js.MaxSafeInteger`.
5. The TypeScript does something else there, such as `toFixed(2)`, a custom character list, or a
   byte limit: the Go is not a copy. Leave it and list it under OPEN with both file:lines.
6. Delete the private copy once nothing in its package uses it, with its test cases. A case the
   `js` package's tests lack is reported under OPEN as `case: <function> <input> -> <output>`, and
   the agent that owns `internal/js` adds it.

## The per-directory pass: sections TR1 to TR6

Each section names Go directories under `packages/orch-go/`. In them, test files excluded, find every
call to `strings.TrimSpace`, `strings.TrimRight`, `strings.TrimLeft`, `strings.TrimFunc`,
`strings.Fields`, `strings.FieldsFunc` and `unicode.IsSpace`, and every regular expression that holds
`\s` or `\S`. For each one, follow "When you replace a call site" above. A regular expression whose
TypeScript twin has `\s` uses `js.SpaceClass`, built into the pattern by string concatenation:
`[` + `js.SpaceClass` + `]`. Add the `js` import to each file you change and remove `strings` or
`unicode` when nothing else in the file uses it. Write every non-ASCII character as an escape.

You follow `go-port/audit/AGENT-RULES.md`: no build, test or lint command. Edit only Go files in your
directories. Report one line: `done: <n> sites changed, <m> left`, then one line per site you left,
as `LEFT: <go file:line> <ts file:line> <what the TypeScript does there>`, or `blocked: <exact error>`.

### TR1
`internal/adapters`

### TR2
`internal/shared`, `internal/agent`

### TR3
`internal/hosts`, `internal/store`, `internal/policy`, `internal/session`, `internal/processidentity`

### TR4
`internal/commands`, every directory under it. Leave these three files alone, another agent has them:
`internal/commands/self.go`, `internal/commands/verbs/events.go`, `internal/commands/spawn/flags.go`.

### TR5
`internal/setup`, `internal/settings`, `internal/cli`, `internal/notify/sinks`, `internal/grants`,
`internal/extensions`, `internal/host`, `internal/log`, `internal/format`, `internal/types`,
`cmd/orch-ding`. In `internal/settings` leave `append-system.go` alone, another agent has it.

### TR6
`internal/daemon/client`, `internal/protocol`, `internal/control`
