# W24 The wizard's prompter, on any terminal

The wizard asks its questions through one port, the prompter. A prompter is bound to a terminal: the
process's own, or the settings editor's. The editor's `lineup` and `models` rows ask through the
wizard's prompter on the editor's terminal, on both sides. TypeScript is written: `Prompter`,
`prompterOn(terminal)` and `consolePrompter` in `packages/orch/src/setup/io.ts`; the model questions
in `src/setup/wizard.ts` take the prompter first; `announced(offers, tell)`, `councilPickers(ask)`,
`readHarnessCatalogue(harnessId, offers)` and `resolveHarnessModels(ask, ...)` in
`src/setup/composition.ts`. Read those three files before a Go task: Go follows them.

Rules for every task: run no command that compiles, tests, builds or checks. No `as` cast, no `any`.
Do only the section named. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".

## T1 TypeScript: the wizard test asks through a fake prompter

New file `packages/orch/test/helpers/prompter.ts`:

```ts
import type { Prompter } from "../../src/setup/io.ts";

/** One question a recording prompter was asked. */
export interface Asked {
  readonly kind: "text" | "select" | "autocomplete" | "multiselect" | "autocompleteMultiselect";
  readonly message: string;
  readonly options: readonly { readonly value: string; readonly label: string; readonly checked?: boolean }[];
  readonly initial: string | undefined;
  readonly maxItems: number | undefined;
}

/** A prompter that records each question and answers it with `answer`: the values chosen, or null
 *  for a cancel. A single-value question takes the first value. Its guide-rail lines land in `lines`. */
export function recordingPrompter(answer: (asked: Asked) => readonly string[] | null): { readonly ask: Prompter; readonly asked: Asked[]; readonly lines: string[] }
```

Implement it with no cast: a single-value question returns `options.find((option) => option.value === first)?.value ?? null`
(the option's own `value` already has the caller's type); a multi-value question returns
`options.filter((option) => chosen.includes(option.value)).map((option) => option.value)`; `text` returns the first value or null.
`step` and `warn` push the message onto `lines`.

Rewrite `packages/orch/test/setup-wizard.test.ts` to the new signatures, keeping every test and every expectation's meaning:
- `selectDefaultModel(ask, harnessId, offered, suggested)`, `selectAllowedModels(ask, harnessId, offered, already)`,
  `selectCouncilModels(ask, harnessId, offered, already)`, `selectMemberThinking(ask, harnessId, model, current)`.
- Delete the `CataloguePicker` import: the type is gone.
- Where a test read `mode`: `"select"` is now `kind: "select"`, the default-model `"autocomplete"` is `kind: "autocomplete"`,
  the list `"multiselect"` is `kind: "multiselect"`, the list `"autocomplete"` is `kind: "autocompleteMultiselect"`.
- `capture()` becomes `recordingPrompter((asked) => asked.options.filter((option) => option.checked).map((option) => option.value))`,
  and a test reads `checked` as the checked option values of `asked[0]`.
- The default-model tests answer with `asked.initial === undefined ? null : [asked.initial]`.
- The thinking test answers `["low"]` and expects the one question's message, option values and initial as today.

## T2 Go: a prompter bound to a terminal (`packages/orch-go/internal/setup/io.go` and the three test fakes)

- `Prompter` gains two methods: `LogStep(message string)` and `LogWarning(message string)`, one progress line and
  one warning line inside the guide rail.
- `defaultPrompter struct{}` becomes
  `terminalPrompter struct { open func() (tui.Terminal, func(), error); line func(text string) }`.
  `open` gives the terminal one prompt runs on and the func that puts it back; `line` writes guide-rail text.
- `var DefaultPrompter Prompter = terminalPrompter{open: tui.OpenTerminal, line: func(text string) { _, _ = io.WriteString(os.Stdout, text) }}`.
- New `func PrompterOn(terminal tui.Terminal) Prompter`: the same prompts on a terminal that is already open.
  `open` returns `terminal, func() {}, nil`; `line` is `terminal.Write(strings.ReplaceAll(text, "\n", "\r\n"))`,
  because that terminal is in raw mode.
- `onTerminal` takes the prompter first: `onTerminal[T any](p terminalPrompter, ask ..., answered ...)` and calls `p.open()`
  in place of `tui.OpenTerminal()`. Every `(defaultPrompter)` method becomes a `(p terminalPrompter)` method that passes `p`.
- `logLine(out io.Writer, mark, message string)` becomes `logText(mark, message string) string`, returning what it wrote.
  `func (p terminalPrompter) LogStep(message string) { p.line(logText(blue(markInfo), message)) }` and
  `LogWarning` with `yellow(markWarn)`. Delete the free functions `LogStep` and `LogWarning`.
- Give `wizardParityPrompter` (`doctor-wizard_parity_test.go`), `scriptedPrompter` (`wizard_test.go`) and
  `fakePrompter` (`setup_test.go`) the two methods with empty bodies.

## T3 Go: the composition asks and tells through the prompter (`internal/setup/wizard.go`, `internal/setup/composition/composition.go`, `internal/settings/shell/compaction.go`)

- `wizard.go` `pickFromCatalogue`: before it builds the options, name the recorded entries the harness no longer lists,
  as TypeScript's `pickFromCatalogue` does. An entry of `already` is unlisted when no offered model has a name
  (`modelNames(model)`) for which `settings.MatchesModelPattern([]string{entry}, name)` holds. When any is unlisted:
  `p.LogWarning(harnessID + " no longer lists " + strings.Join(unlisted, ", ") + ". Pick its current name below; this pick replaces the old one.")`.
  If `internal/setup` cannot import `internal/settings` without an import cycle, report blocked with the cycle.
- `composition.go` `ReadHarnessCatalogue(ctx, harnessID, offers)`: drop the `interactive` parameter and every log line.
  It asks, fails with `orchd reported nothing for <id>` on an empty answer, and returns the one offer.
- New `func Announced(offers HarnessOffers, p setup.Prompter) HarnessOffers`: a `HarnessOffers` that, for each harness asked,
  calls `p.LogStep(fmt.Sprintf("asking %s which models it can run...", id))`, then asks `offers`, then for each offer returned
  calls `p.LogStep(fmt.Sprintf("%s lists %d models", offer.Id, len(offer.Models)))` when it lists any, else
  `p.LogWarning(emptyCatalogueHint(string(offer.Id), offer.SignIn))`. An error from `offers` is returned as it is.
- `ResolveHarnessModels`: `listed := offers`, and `listed = Announced(offers, p)` when `interactive`; read through `listed`.
- `ResolveCouncilModels`: `ReadHarnessCatalogue(ctx, id, offers)`.
- New `func CouncilPickersOn(p setup.Prompter) CouncilPickers`: `Models` calls
  `setup.SelectCouncilModels(p, string(harness), launchable, recorded)` and returns nil for a nil answer, else the values;
  `Thinking` calls `setup.SelectMemberThinking(p, string(harness), spec, initial)`.
- `compaction.go:70`: `composition.ReadHarnessCatalogue(ctx, harness, offers)`.

## T4 Go: the editor's two model rows ask through the wizard (`internal/settings/shell/lineup.go`, `models.go`)

- `lineup.go` `EditLineup`: `p := setup.PrompterOn(session.Terminal)`, then
  `composition.ResolveCouncilModels(ctx, current, composition.Announced(offers, p), current.Enabled.Adapters, composition.CouncilPickersOn(p))`.
  Delete `councilPickers`.
- `models.go` `EditModels`: `composition.ResolveHarnessModels(ctx, setup.PrompterOn(session.Terminal), &current, offers, nil, current.Enabled.Adapters, true)`.
  Delete `sessionPrompter` with every method, `optionNotes` and `modelSpecs`.
- Fix the imports of both files to what is left in use.
