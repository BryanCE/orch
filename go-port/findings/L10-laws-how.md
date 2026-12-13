# L10 — How a law and its facts are added

## Thinking topic files

`packages/orch/laws/Thinking.bend` — the model (data types and executable resolution behavior).

```bend
# How much a model thinks, as resolveThinking in src/policy/thinking.ts decides it: the flag,
# then the model spec's suffix, then this harness's entry in defaults.thinking_by_harness, then
# defaults.thinking. A source that names no level is skipped.
import Base

type Level is Data:
  LevelOff{}
  LevelMinimal{}
  LevelLow{}
  LevelMedium{}
  LevelHigh{}
  LevelXhigh{}
  LevelMax{}

type Pick is Data:
  PickAbsent{}
  PickLevel{level: Level}
  PickJunk{shown: String}

type Override is Data:
  OverrideNone{}
  OverrideOwn{pick: Pick}
  OverrideOther{level: Level}

type ThinkingRow is Data:
  ThinkingRow{flag: Pick, suffix: Pick, override: Override, fallback: Level, answer: Level}

def or_pick(pick: Pick, otherwise: Level) -> Level:
  match pick:
    case PickLevel{level}:
      level
    case PickAbsent{}:
      otherwise
    case PickJunk{_}:
      otherwise

def or_override(override: Override, otherwise: Level) -> Level:
  match override:
    case OverrideOwn{pick}:
      or_pick(pick, otherwise)
    case OverrideNone{}:
      otherwise
    case OverrideOther{_}:
      otherwise

def resolve_thinking(flag: Pick, suffix: Pick, override: Override, fallback: Level) -> Level:
  or_pick(flag, or_pick(suffix, or_override(override, fallback)))

def show_level(level: Level) -> String:
  match level:
    case LevelOff{}:
      "off"
    case LevelMinimal{}:
      "minimal"
    case LevelLow{}:
      "low"
    case LevelMedium{}:
      "medium"
    case LevelHigh{}:
      "high"
    case LevelXhigh{}:
      "xhigh"
    case LevelMax{}:
      "max"

def show_pick(pick: Pick) -> String:
  match pick:
    case PickAbsent{}:
      "absent"
    case PickLevel{level}:
      show_level(level)
    case PickJunk{shown}:
      "junk " ++ shown

def show_override(override: Override) -> String:
  match override:
    case OverrideNone{}:
      "none"
    case OverrideOwn{pick}:
      "own " ++ show_pick(pick)
    case OverrideOther{level}:
      "other " ++ show_level(level)

def show_input(flag: Pick, suffix: Pick, override: Override, fallback: Level) -> String:
  "flag=" ++ show_pick(flag) ++ " suffix=" ++ show_pick(suffix) ++ " harness=" ++ show_override(override) ++ " default=" ++ show_level(fallback)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+flag: Pick, +suffix: Pick, +override: Override, +fallback: Level, answer: Level, rest: List<String>) -> List<String>:
  +want = show_level(resolve_thinking(flag, suffix, override, fallback))
  +got = show_level(answer)
  keep(show_input(flag, suffix, override, fallback) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<ThinkingRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{ThinkingRow{flag, suffix, override, fallback, answer}, rest}:
      check_row(flag, suffix, override, fallback, answer, disagreements(rest))

def inputs(rows: List<ThinkingRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{ThinkingRow{flag, suffix, override, fallback, _}, rest}:
      show_input(flag, suffix, override, fallback) <> inputs(rest)

def flags() -> List<Pick>:
  [PickAbsent{}, PickLevel{LevelHigh{}}, PickJunk{"\"bogus\""}]

def suffixes() -> List<Pick>:
  [PickAbsent{}, PickLevel{LevelLow{}}, PickJunk{"\"bogus\""}]

def overrides() -> List<Override>:
  [OverrideNone{}, OverrideOwn{PickLevel{LevelMedium{}}}, OverrideOther{LevelMinimal{}}]

def domain_overrides(+flag: Pick, +suffix: Pick, xs: List<Override>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{override, rest}:
      show_input(flag, suffix, override, LevelOff{}) <> domain_overrides(flag, suffix, rest)

def domain_suffixes(+flag: Pick, xs: List<Pick>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{suffix, rest}:
      List.append(&1, String, domain_overrides(flag, suffix, overrides()), domain_suffixes(flag, rest))

def domain_flags(xs: List<Pick>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{flag, rest}:
      List.append(&1, String, domain_suffixes(flag, suffixes()), domain_flags(rest))

def domain() -> List<String>:
  domain_flags(flags())
```

`packages/orch/laws/ThinkingLaws.bend` — topic specification, contrasting the code facts with the model and stating universal precedence properties.

```bend
# The laws of thinking-level resolution: resolveThinking answers what Thinking.bend answers for
# every probe, and the precedence below holds for every level and every value.
import Base
import ./Thinking.bend as Thinking
import ./ThinkingFacts.bend as Facts

law thinking_covers_domain:
  {Thinking.inputs(Facts.thinking_rows()) == Thinking.domain() : List<String>}

law thinking_matches_model:
  {Thinking.disagreements(Facts.thinking_rows()) == [] : List<String>}

law thinking_flag_decides:
  for level: Thinking.Level
  for suffix: Thinking.Pick
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickLevel{level}, suffix, override, fallback) == level : Thinking.Level}

law thinking_suffix_decides_without_flag:
  for level: Thinking.Level
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickAbsent{}, Thinking.PickLevel{level}, override, fallback) == level : Thinking.Level}

law thinking_suffix_decides_past_junk_flag:
  for shown: String
  for level: Thinking.Level
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickJunk{shown}, Thinking.PickLevel{level}, override, fallback) == level : Thinking.Level}

law thinking_other_harness_ignored:
  for flag: Thinking.Pick
  for suffix: Thinking.Pick
  for other: Thinking.Level
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(flag, suffix, Thinking.OverrideOther{other}, fallback) == Thinking.resolve_thinking(flag, suffix, Thinking.OverrideNone{}, fallback) : Thinking.Level}

law thinking_default_last:
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickAbsent{}, Thinking.PickAbsent{}, Thinking.OverrideNone{}, fallback) == fallback : Thinking.Level}
```

`packages/orch/laws/ThinkingProof.bend` — proof declarations; `{==}` directs Bend to reduce/check each corresponding law.

```bend
# The proofs of ThinkingLaws.bend.
import Base
import ./Thinking.bend as Thinking
import ./ThinkingLaws.bend as Laws

def Laws.thinking_covers_domain():
  {==}

def Laws.thinking_matches_model():
  {==}

def Laws.thinking_flag_decides(level, suffix, override, fallback):
  {==}

def Laws.thinking_suffix_decides_without_flag(level, override, fallback):
  {==}

def Laws.thinking_suffix_decides_past_junk_flag(shown, level, override, fallback):
  {==}

def Laws.thinking_other_harness_ignored(flag, suffix, other, fallback):
  {==}

def Laws.thinking_default_last(fallback):
  {==}
```

`packages/orch/laws/ThinkingFacts.bend` — generated observations from the implementation, encoding each probe and its returned value.

```bend
# Written by scripts/laws/facts.ts from the code. Never edit it: it is written again every run.
import Base
import ./Thinking.bend as Thinking

# Every probe, and the level resolveThinking answers for it.
def thinking_rows() -> List<Thinking.ThinkingRow>:
  [
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickAbsent{}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickAbsent{}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelMedium{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickAbsent{}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelMedium{}},
    Thinking.ThinkingRow{Thinking.PickAbsent{}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickAbsent{}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickAbsent{}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickAbsent{}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickLevel{Thinking.LevelHigh{}}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelHigh{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickAbsent{}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickAbsent{}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelMedium{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickAbsent{}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickLevel{Thinking.LevelLow{}}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelLow{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideNone{}, Thinking.LevelOff{}, Thinking.LevelOff{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOwn{Thinking.PickLevel{Thinking.LevelMedium{}}}, Thinking.LevelOff{}, Thinking.LevelMedium{}},
    Thinking.ThinkingRow{Thinking.PickJunk{"\"bogus\""}, Thinking.PickJunk{"\"bogus\""}, Thinking.OverrideOther{Thinking.LevelMinimal{}}, Thinking.LevelOff{}, Thinking.LevelOff{}},
  ]
```

## Facts generation and law wiring

`packages/orch/scripts/laws/bend.ts` is the shared Bend literal/file formatter. Full source:

```ts
/** Bend source for the facts file: literals, lists and defs, written the one way. */

/** A Bend string literal. */
export function bendString(text: string): string {
  return JSON.stringify(text);
}

/** A Bend natural number literal. */
export function bendNat(value: number): string {
  if (!Number.isSafeInteger(value) || value < 0) throw new Error(`not a natural number: ${value}`);
  return `${value}n`;
}

export function bendBool(value: boolean): string {
  return value ? "True{}" : "False{}";
}

/** A list literal, one item per line under a def body. */
export function bendList(items: readonly string[]): string {
  if (items.length === 0) return "  []";
  return ["  [", ...items.map((item) => `    ${item},`), "  ]"].join("\n");
}

/** A def with no parameters: `name() -> type`, returning `body`, a value already indented. */
export function bendDef(doc: string, name: string, type: string, body: string): string {
  return `# ${doc}\ndef ${name}() -> ${type}:\n${body}`;
}

/** One topic's facts, written to laws/<topic>Facts.bend beside the topic's model,
 *  laws/<topic>.bend, which the facts file imports under the topic's name. */
export interface FactsFile {
  topic: string;
  defs: string[];
  /** Imports past the topic's own model, for a topic whose rows name another model's terms. */
  imports?: string[];
}

/** The text of a facts file: a header naming its writer, its imports, then its defs. */
export function factsFileText(imports: readonly string[], defs: readonly string[]): string {
  const header = [
    "# Written by scripts/laws/facts.ts from the code. Never edit it: it is written again every run.",
    "import Base",
    ...imports,
  ].join("\n");
  return `${[header, ...defs].join("\n\n")}\n`;
}
```

`packages/orch/scripts/laws/facts.ts` reads code-derived facts and dispatches topic fact producers; full source:

```ts
#!/usr/bin/env bun
/**
 * Writes the facts the laws in laws/ hold orch's code to, read from the code itself.
 *
 * - laws/Facts.bend: the rule facts, read off the source text and constants.
 * - laws/<topic>Facts.bend: one per entry in TOPICS, from scripts/laws/topics/. Each runs orch's own
 *   functions and views over their whole input domain, in a temp store it deletes after.
 *
 * `bun run laws` writes these, then checks laws/PROOF.bend. Named topics (`facts.ts tasks`) write
 * only theirs, so one topic is checked while another is half written:
 * `bun scripts/laws/facts.ts tasks && bend laws/TasksProof.bend --verdict`.
 */
import { writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { PRESENCE_SCHEMA } from "../../src/presence/schema.ts";
import { SETTINGS_SCHEMA } from "../../src/settings/schema.ts";
import { bendDef, bendNat, factsFileText, type FactsFile } from "./bend.ts";
import { sourceFacts } from "./source.ts";
import { facts as agentStatesFacts } from "./topics/agent-states.ts";
import { facts as callersFacts } from "./topics/callers.ts";
import { facts as closeFacts } from "./topics/close.ts";
import { facts as guardSettingsFacts } from "./topics/guard-settings.ts";
import { facts as layersFacts } from "./topics/layers.ts";
import { facts as operatorFacts } from "./topics/operator.ts";
import { facts as orphansFacts } from "./topics/orphans.ts";
import { facts as tasksFacts } from "./topics/tasks.ts";
import { facts as thinkingFacts } from "./topics/thinking.ts";

const packageRoot = resolve(import.meta.dirname, "..", "..");
const lawsDir = join(packageRoot, "laws");

/** Every topic, by the name `facts.ts <topic>` takes. A topic module exports `facts()`. */
const TOPICS: Readonly<Record<string, () => FactsFile | Promise<FactsFile>>> = {
  "agent-states": agentStatesFacts,
  callers: callersFacts,
  close: closeFacts,
  "guard-settings": guardSettingsFacts,
  layers: layersFacts,
  operator: operatorFacts,
  orphans: orphansFacts,
  tasks: tasksFacts,
  thinking: thinkingFacts,
};

writeFileSync(join(lawsDir, "Facts.bend"), factsFileText([], [
  ...sourceFacts(packageRoot),
  bendDef("Rule 14: SETTINGS_SCHEMA in src/settings/schema.ts.", "settings_schema", "Nat", `  ${bendNat(SETTINGS_SCHEMA)}`),
  bendDef("Rule 14: PRESENCE_SCHEMA in src/presence/schema.ts.", "presence_schema", "Nat", `  ${bendNat(PRESENCE_SCHEMA)}`),
]));

/** The topics named on the command line, or every topic. */
function chosenTopics(named: readonly string[]): (() => FactsFile | Promise<FactsFile>)[] {
  if (named.length === 0) return Object.values(TOPICS);
  return named.map((name) => {
    const facts = TOPICS[name];
    if (facts === undefined) throw new Error(`no topic ${name}: one of ${Object.keys(TOPICS).join(", ")}`);
    return facts;
  });
}

for (const facts of chosenTopics(process.argv.slice(2))) {
  const { topic, defs, imports = [] } = await facts();
  writeFileSync(join(lawsDir, `${topic}Facts.bend`), factsFileText([`import ./${topic}.bend as ${topic}`, ...imports], defs));
}
```

The exact Thinking lines in `packages/orch/laws/LAWS.bend` are `import ./ThinkingLaws.bend as ThinkingLaws` (line 18); Thinking Laws are imported in `packages/orch/laws/PROOF.bend` by `import ./ThinkingProof.bend as ThinkingProof` (line 14). `ThinkingLaws.bend` imports its model and facts with `import ./Thinking.bend as Thinking` and `import ./ThinkingFacts.bend as Facts`.

## Source-derived laws

`runtime_portable` is stated in `packages/orch/laws/LAWS.bend:20-22`:

```bend
# Rule 6: runtime code names no `Bun.*` API and imports no `bun:*` module.
law runtime_portable:
  {Facts.bun_api_uses() == [] : List<String>}
```

The corresponding proof in `packages/orch/laws/PROOF.bend:15-16` is:

```bend
def Laws.runtime_portable():
  {==}
```

Its Facts definition (`packages/orch/laws/Facts.bend`) is:

```bend
# Rule 6: every use of a Bun API or a bun: module in src/ and extensions/.
def bun_api_uses() -> List<String>:
  []
```

`packages/orch/scripts/laws/source.ts` supplies that definition by scanning `src/` and `extensions/` TypeScript files; the exact source is:

```ts
const RUNTIME_DIRS = ["src", "extensions"];
const BUN_API = /\bBun\.[A-Za-z]|["']bun:[a-z]+["']/;

export function sourceFacts(packageRoot: string): string[] {
  const runtime = RUNTIME_DIRS.flatMap((dir) => sourceFiles(join(packageRoot, dir))).sort();
  return [
    bendDef(
      "Rule 6: every use of a Bun API or a bun: module in src/ and extensions/.",
      "bun_api_uses", "List<String>",
      bendList(uses(packageRoot, runtime, BUN_API).map(bendString)),
    ),
    // other facts...
  ];
}
```

The helpers producing it: `sourceFiles` recursively retains `.ts` files; `withoutComments` blanks line/block comments but leaves literals and line positions intact; `uses` scans each remaining line against the regexp and emits `${relative(root, file)}:${index + 1}`. `sourceFacts` passes that list through `bendString` and `bendList` into `bendDef`.

`no_import_cycles` is stated in `packages/orch/laws/LAWS.bend:77-80`:

```bend
# No module loads another that loads it back. In a cycle one module runs before the other has
# finished, so a `const` it reads is uninitialised and the process fails at load.
law no_import_cycles:
  {Facts.import_cycles() == [] : List<String>}
```

Its proof in `packages/orch/laws/PROOF.bend:27-28`:

```bend
def Laws.no_import_cycles():
  {==}
```

Facts definition (`packages/orch/laws/Facts.bend`):

```bend
# Every group of src/ and extensions/ modules that load each other at runtime.
def import_cycles() -> List<String>:
  []
```

`source.ts` makes it from `importCycles(packageRoot, runtime).map(bendString)`, passed as a `List<String>` to `bendDef("Every group of src/ and extensions/ modules that load each other at runtime.", "import_cycles", ...)`. `importCycles` resolves runtime value-import edges among known runtime source files, finds strongly connected groups with Tarjan-style `index`/`low`/stack traversal, includes self-imports, and emits sorted paths joined with ` <-> `. Value edges come from `VALUE_IMPORT`; type-only imports and all-type named lists are excluded by `TYPE_ONLY_LIST`.

## Running the proofs / failure output

`packages/orch/package.json` defines `check` as `bun run --parallel --no-exit-on-error lint tc check:bridge check:layers check:protocol laws`; its `laws` script is `bun scripts/laws/facts.ts && bun ../../scripts/bend.ts laws/PROOF.bend --verdict`. Thus the law path, step by step: `bun check` enters the package check script; `laws` runs the TypeScript facts writer (writing `laws/Facts.bend` and every registered topic facts file), then `scripts/bend.ts` spawns `bend laws/PROOF.bend --verdict` with inherited stdio. On Windows that wrapper instead invokes `wsl.exe --cd <cwd> --exec bash -ic 'exec bend "$@"' bend ...args`; it exits with Bend's status (or 1 if status is null). The wrapper source has no custom output formatting: output is Bend's inherited stdout/stderr. On a failed proof the laws' own description says the false side is printed as the differing side (“with what breaks it as the side that differs”); exact rendered failure text is not specified in these scripts.

## garm facts

`packages/garm/examples/facts.rs` writes `laws/VerifierFacts.bend`: `main` enumerates probes, calls the Rust `verify` implementation, formats `Verifier.VerifierRow` terms, and writes a generated file importing `Base`, `./Consent.bend as C`, and `./Verifier.bend as Verifier`. `packages/garm/examples/grant_facts.rs` writes `GrantsFacts.bend`, `SigningFacts.bend`, and `RollbackFacts.bend`; it runs `call::answer` over probes using fresh temporary histories, creates Bend terms, and uses `save`/`write` to build defs and imports. `examples/support/mod.rs::write_laws_file(file, text)` joins `CARGO_MANIFEST_DIR/laws/file` and writes the text there.

The `check` script in `packages/garm/package.json` runs `cargo clippy --all-targets --quiet -- -D warnings && cargo test --quiet && bun run laws`. The `laws` script runs `cargo run --quiet --example facts && cargo run --quiet --example grant_facts && bun ../../scripts/bend.ts laws/PROOF.bend --verdict`. `packages/garm/laws/PROOF.bend` imports each topic's proof module. `packages/garm/laws/LAWS.bend` is not present; garm's proof root is `PROOF.bend` and its law modules are imported there.

## Adding GoLayers whose external facts writer targets `packages/orch-go/laws/GoLayersFacts.bend`

1. Create `packages/orch-go/laws/GoLayers.bend` for the model, declaring the data terms and helpers its law/facts rows need.
2. Create the Go facts writer in the Go project (not an orch TypeScript topic), writing the generated Bend facts to exactly `packages/orch-go/laws/GoLayersFacts.bend`; have the facts file import `Base` and `./GoLayers.bend as GoLayers`, then define typed fact functions with `def name() -> ...:` and Bend literals/terms.
3. Create `packages/orch-go/laws/GoLayersLaws.bend`; import `Base`, `./GoLayers.bend as GoLayers`, and `./GoLayersFacts.bend as Facts`; express each proposition with `law name:` and its typed expression.
4. Create `packages/orch-go/laws/GoLayersProof.bend`; import `Base`, model and laws, then define each `Laws.<law-name>(...)` with `{==}` or the appropriate case proof.
5. Create/edit `packages/orch-go/laws/LAWS.bend` to import the new `GoLayersLaws.bend` (and its Facts root as needed by any top-level laws).
6. Create/edit `packages/orch-go/laws/PROOF.bend` to import `GoLayersProof.bend` and make it part of the proof root.
7. Configure the Go project's check/law command to run its Go facts writer before `bend laws/PROOF.bend --verdict`, using `scripts/bend.ts` if running from a Windows host. The orch TS `facts.ts` TOPICS table is not the writer for this external Go facts file.
