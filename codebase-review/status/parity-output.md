# Output differences

Read-only text/JSON render paths compared; this is code inspection, not runtime verification.

- status | `packages/orch/src/commands/status/table.ts:65` | `packages/orch-go/internal/commands/status/table.go:83` | Go substitutes `headless` when a pane-less row has no backend; TS uses `headless` too. No difference found in column order in these renderers (`status/table.ts:155-220`, Go `status/table.go:150-280`).
- settings | `packages/orch/src/commands/settings.ts:471` | `packages/orch-go/internal/commands/verbs/settings.go:1040` | Map/object iteration order differs for nested map values: TS `displayValue`/JSON preserve JS property order, while Go settings rendering orders map keys differently; `models.allowed` therefore prints `pi` then `claude` in TS and `claude` then `pi` in Go. Go JSON follows its ordered settings document, but nested maps are separately rendered (`settings.go:1000-1090`).
- result | `packages/orch/src/commands/results.ts:94-117` | `packages/orch-go/internal/commands/verbs/results.go:140-220` | No render difference found: single missing result refuses; multi-target missing entries print and set failure exit status; JSON shape and human headers align.
- peek | `packages/orch/src/commands/panes.ts:110-136` | `packages/orch-go/internal/commands/verbs/panes.go:296-340` | No render difference found: answer path, host line, screen notice, JSON fields, and final newline align.
- questions | `packages/orch/src/commands/results.ts:133-161` | `packages/orch-go/internal/commands/verbs/results.go:238-318` | No human/JSON layout difference found; both show a space prefix only for `--all` with multiple spaces, and both print the same empty message.
- whoami | `packages/orch/src/commands/whoami.ts:18-115` | `packages/orch-go/internal/commands/whoami.go:20-175` | Go does not include `stored session token ... claimed ...`/`sent session id ...` identically when optional values are explicitly empty: generated Go optional handling distinguishes unset from empty, while TS uses nullish fallback. Normal populated and absent cases align.
- orchs | `packages/orch/src/commands/orchs.ts:8-56` | `packages/orch-go/internal/commands/orchs.go:29-106` | No list-render difference found; table headers/order and no-live message match. JSON is compact in both.
- host | `packages/orch/src/commands/host.ts:76-105` | `packages/orch-go/internal/commands/verbs/host.go:120-205` | No confirmed list/check output difference in compared renderers; details and error/exit paths need runtime comparison for host-specific variants.
- queue | `packages/orch/src/commands/queue.ts:29-53` | `packages/orch-go/internal/commands/queue.go:1-160` | No confirmed list layout difference; both use ID, STATE, LANE, ATTEMPTS, AGENT, TASK, ERROR columns and the same empty text. JSON key/order behavior is encoder-dependent and not proven identical.
- models | `packages/orch/src/commands/models.ts:77-94` | `packages/orch-go/internal/commands/verbs/models.go:132-151` | No table/header or empty-section difference found. JSON encoding and error text were not verified for all edge cases.
- events | `packages/orch/src/commands/events.ts:238-256` | `packages/orch-go/internal/commands/verbs/events.go:350-420` | Event rendering delegates to distinct TS/Go renderers; full field-order and escaping equivalence is not established by the handler code inspected. No specific text mismatch confirmed.
- help | `packages/orch/src/commands/registry.ts:39-48` | `packages/orch-go/internal/cli/doc.go:1-31` | TS help is generated from the registry; Go reads packaged doctrine files. These are different sources, so wording/usage can diverge. Go trims only the end of the file; TS generation is in `commands/help.ts`.

# internal/js

Caller count is distinct non-test Go files directly using the function (not number of call expressions).

| function | callers | replacement |
|---|---:|---|
| `IsInteger` | 2 | `math.Trunc` plus `math.IsNaN`/`math.IsInf`; no single stdlib equivalent (`strconv.ParseFloat` for text parsing). |
| `IsSafeInteger` | 5 | `math.Trunc`, `math.IsNaN`/`math.IsInf`, `math.Abs`; safe bound remains JS-specific. |
| `IsSpace` | 2 | `unicode.IsSpace` is not equivalent: keep JS WhiteSpace/LineTerminator rule; notably U+0085 is excluded. |
| `Trim` | 40+ | `strings.TrimSpace` is not equivalent: keep ECMAScript trim character set (U+0085 exclusion and BOM inclusion). |
| `TrimEnd` | 5 | `strings.TrimRightFunc` works only with the same custom ECMAScript predicate; no exact standard helper. |
| `Fields` | 9 | `strings.Fields` differs on Unicode whitespace; keep JS `\s` rule. |
| `Number` | 13 | `strconv.FormatFloat` alone differs in exponent thresholds, exponent sign/zero formatting, and special values; keep JS number-string rule. |
| `Quote` | 6 | `encoding/json.Marshal` differs in escaping `<`, `>`, `&`, U+2028/U+2029; keep JSON.stringify string escaping rule. |
| `ArrayIndex` | 2 | No standard-library replacement; keep ECMAScript canonical array-index key rule (0 through 2^32-2). |
| `Copy` | 1 | No JS-specific rule needed; ordinary Go pointer copy (`if p != nil { v := *p; ... }`). |
| `Convert` | 1 | No JS-specific rule needed; ordinary Go conversion with nil handling. |

`MaxSafeInteger` and `SpaceClass` are exported values, not functions. They encode the same JS-safe-integer bound and ECMAScript whitespace set used by the helpers (`packages/orch-go/internal/js/js.go:12-24,37-41`).
