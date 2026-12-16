# CLAUDE.md. Rules for this repo. Non-negotiable.

# ORCH IS NEVER COUPLED TO A PLEXER OR A HARNESS.
Main orch code and CLI commands never depend on a specific plexer or harness. The daemon exists so a command can resolve its own target. `orch result <pane>` is invalid because a pane is a plexer coordinate; the command takes an agent and resolves the rest.

Layout: the repo root is a private bun workspace. The orch package (`@bryance/orch`) is `packages/orch/`, holding `src/`, `test/`, `bin/`, `extensions/`, `scripts/`, `skills/`, `drizzle/`. The web UI is `packages/web/`. Relative paths in the rules below are inside `packages/orch/` unless they start with `packages/`.

A rule that names a file under `docs/rules/` continues in that file, and the file binds like the rule. Read it before the work the rule names.

Scripts: every verb runs from the root. A bare verb covers the whole workspace (`bun check`), and `:orch` or `:web` scopes it to one package (`bun run check:web`). Read `docs/rules/scripts.md` before adding or editing a `package.json` script.

# RULE #1. NEVER BUILD. NEVER MIGRATE. NEVER GENERATE. NEVER RELOAD. ASK BRYAN.
User-only, no exceptions, not through a worker or subagent or orch verb, not "just to test":
- `bun run build:orch:dev`, `bun run build`, `bun run build:orch`, `bun run build:web`, `bun build`, `npm pack`, `npm install -g`, `npm i -g`
- `bun db:gen`, `bun db:mig`, `bun db:reset`, `drizzle-kit`, editing `drizzle/` or any `migration.sql`
- `orch daemon reload`, `orch daemon stop`
- Any installed `orch` verb (`orch setup`, `orch doctor`, `orch daemon start`, anything under `$(npm prefix -g)/bin/orch`), `bun reinstall`, `bun run build:dev`. The one exception: when Bryan invokes the `orch` skill, the agent-lifecycle verbs it names (`orch spawn`, `dispatch`, `monitor`, `result`, and the rest of the skill) are allowed for that task. Nothing else, and never outside the skill.
- Any script under `packages/orch/scripts/` that starts a process: `bench-daemon.ts`, `reset.ts`, `retire-daemon.ts`. Benchmarks are Bryan's to run; he pastes the tables.
- Any probe that executes orch or a bundle from `dist/` to "see what it does", through `script`, a pty, `timeout`, or a copy in the scratchpad
For any source change, the hand-off is the one command `bun run build:orch:dev`: it stops orchd, builds, installs, runs `orch doctor -y`, and starts orchd on the new code. A daemon command after it is redundant. Check any `orch` verb you hand over against `src/commands/registry.ts`. When a change needs one of these, stop, hand Bryan the command, and wait until he says it ran. Never poll, never assume, never retry. The only things run without asking are `bun check` and the scoped `bun test` in Rule 0 and 0.1, the laws in Rule 22, `cargo check`, `cargo clippy` and `cargo test` in `packages/garm/` (once per batch of edits, never in a loop), building garm for Windows with `cargo zigbuild` and running it from WSL to test a signer (say first when it will show a prompt), and read-only shell (`grep`, `cat`, `ls`, `git log`, `git status`, `which`).

# RULE 0. WHOEVER EDITS A FILE RUNS `bun check` ON IT.
Whoever edits a file runs `bun check` on it and pastes the clean output. `bun test` is scoped to touched files, always.delete the rest of thefile 

# RULE 0.1. TESTS: ONLY THE FILES YOU TOUCHED, ON THE SIDE THAT OWNS THE DISK, ONCE. SOME ARE BRYAN-ONLY.
Every test lives in `packages/orch/test/` and runs under the plain `bun test` runner. The one exception is `packages/orch/test-git/*.gittest.ts`: tests that run git for real. `bun test` never discovers them (the name matches no test pattern, the directory is outside `./test`); `bun run test:git` runs them, and only Bryan runs it.

A test under `test/` never runs a git command and never passes `--worktree`. A test that must run git goes in `test-git/`, runs every git command inside a repository it made under the temp dir (`tempGitRepo` in `test/helpers/tempdir.ts`), and removes it after. A worktree or a branch in the checkout is never a test's to make; the checkout is Bryan's.

Bryan-only, never run by anyone else, no exceptions: `test/smoke.sh`, `bun run test:git`, and any test that opens a pane, a window, or a terminal, or drives a real plexer. They open terminals on Bryan's screen while he works. Running one without his say-so is a firing offence. Bryan runs them and pastes the output. You fix what is in it.

Everything else: run the test files your change touched, once, after the edits are complete. Not before, not again, not five times in a row. Pick them by what imports the changed module directly, not by a grep over the test tree, because a broad grep pulls in Bryan-only files. The full suite is Bryan's. He runs it and pastes it to you.

Bryan works from two places: WSL only at home, Windows plus WSL at the office. The checkout can live on either filesystem, and crossing the boundary in either direction is slow enough to time out tests that pass in a second on the side that owns the disk. Run `git rev-parse --show-toplevel` once and pick the side that owns it:
- Checkout under `/mnt/<drive>/…` (Windows disk): run through the Windows side.
  ```
  WINROOT=$(wslpath -w "$(git rev-parse --show-toplevel)"); powershell.exe -NoProfile -Command "cd '$WINROOT\packages\orch'; bun test <the files you touched>"
  ```
- Checkout anywhere else (`/home/…`, WSL disk): run WSL's bun from the root with root-relative paths. Not `bun --filter … test` and not `bun --cwd … test`. Both hit the package's `test` script and run the whole suite.
  ```
  bun test packages/orch/test/<the files you touched>
  ```
Never run tests across the boundary. A `\\wsl$` read from powershell is as slow as a `/mnt/c` read from WSL.
The same holds for every toolchain run, not only tests: `go`, `gofmt`, `bun`, `node`, `npm`, `cargo`. On a `/mnt/<drive>` checkout, run each one through PowerShell 7 (`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd <windows path>; <cmd>"`). `.claude/hooks/no-cross-boundary.sh` blocks a WSL run; `cargo zigbuild` stays allowed for garm's Windows build. A timeout from a cross-boundary run is not a finding. Do not report it, bump a timeout, or profile it.

# RULE 1. BRYAN'S FILE IS GROUND TRUTH. NEVER ARGUE WITH IT.
A file or output he hands you is the current state. Never call it stale, cached, a snapshot, or outdated. Never re-characterize it as "just warnings" or "only fallow". Open it. Fix every item.

# RULE 2. DO NOT ARGUE. FIX IT.
No debating counts, severity, or whether it matters. If it is in the file or Bryan said fix it, fix it. Zero pushback, zero caveats, zero "actually".

# RULE 6. RUNTIME-PORTABLE CODE. BUN IS A BUILD TOOL ONLY.
Runtime code in `src/` and `extensions/` must run under any JS runtime: node, deno, bun, whatever comes next. Target the `node:` builtins, the baseline every runtime implements. No `Bun.*` API, no `bun:*` import, no deno globals. The one exception is `bun:sqlite` as a guarded fallback behind `node:sqlite` in `packages/orch/src/store/connection.ts`. Use `node:child_process`, `node:fs`, timers. `bun:test` in `test/` is fine. The installed `orch` runs the packaged `dist/bin/orch.js`, not `bin/orch.ts`, so CLI source edits need Bryan's `bun run build:orch:dev` to take effect.

# RULE 8. NO LEGACY. NO BACK-COMPAT. ONE SHAPE.
Nothing has published. There is exactly one current shape for every record, config, and file. Never write code that accepts, migrates, or special-cases old data. Old records are malformed: reap them or error. When a shape changes, fix every writer, reader, fixture, and test in the same change.

# RULE 9. THE HARNESS x PLEXER ARCHITECTURE IS BINDING.
`learnings/2026-07-16-harness-plexer-architecture.md` is law. Hexagonal ports, then Bridge, then per-tool Adapter, then capability-negotiated Strategy, then Provider factory, then one control dispatcher, then static enforcement. No pair code. Wire formats live in exactly one adapter. Branch on caps, never on adapter or backend id. All control traffic goes through the one dispatcher. Composition lives in `$ORCH_DIR/settings.json`, JSON, never TOML. Doctor verifies declared against reality. Read `learnings/` before touching adapters, backends, daemon, or setup. Deviating gets you fired.
Read `docs/rules/harness-plexer.md` before adding or changing a harness, backend, form, protocol or channel. It defines each one.

# RULE 10. PER-HARNESS CODE LIVES IN `extensions/<harness>/`.
`extensions/pi/`, `extensions/claude/`, `extensions/codex/`. Never a generic name (`bridge`, `shim`), never in `scripts/`. `scripts/` is build tooling.
Read `docs/rules/harness-plexer.md` before editing `extensions/`, `src/backends/`, `src/acp/`, `src/presence/`, `src/bridge-bundles/` or a `build:*` script. It says where plexer-gated code and protocol code go, how a harness reports presence, how bundles are named, and what `scripts/check-bridge.ts` enforces.

# RULE 11. ORCH OWNS EVERY AGENT. AN ORCHESTRATOR IS AN AGENT. ENVIRONMENT IS NEVER IDENTITY.
The agent model in `docs/rules/agent-model.md` is law, same standing as Rule 9. It binds identity, keys, registration, spawn, ownership, environment, reaping, and the backend port. Read it before touching any of them or an agent table in `src/db/schema.ts`. The code is the documentation. A job in flight keeps its plan, findings and task list in one directory at the repo root named for the job (`acp/`), and the directory goes when the job lands. `learnings/` holds outside research only, never plans, never task lists.

# RULE 12. PUBLISHING IS USER-ONLY. NEVER WRITE INTO THE INSTALLED TREE.
Only Bryan's `bun run build:orch:dev` writes to `~/.local/lib/node_modules/@bryance/orch/`, `~/.pi/agent/extensions/`, or any global location. Not `bun build --outfile`, not `npm install -g`, not a symlink, not an orch verb, not a worker, not "just to test". Builds go to `dist/` or a temp dir and stop.

# RULE 13. NO `as` CASTS. NO `any`. FIX THE TYPE.
`as X` only when there is no other way. `as unknown as X` never. `any` never. A fixture that fails a type gets a typed factory that builds the complete value. A wrong shape gets a real type guard. A wrong signature gets fixed. A gate error is the compiler telling you the code is wrong. Casting deletes the message, not the bug.

# RULE 14. NEVER BUMP A SCHEMA VERSION.
Frozen until Bryan removes this rule: `SETTINGS_SCHEMA` (`src/settings/schema.ts`) is 1, `PRESENCE_SCHEMA` (`src/presence/schema.ts`) is 1, `version` in every `package.json` stays put, and so does every future version constant. When a shape changes, change the shape and every writer, reader, fixture, and test. Do not touch the number. A fixture that disagrees with the constant is the fixture being wrong.

# RULE 15. NEVER `cd` INTO THE DIRECTORY YOU ARE IN.
The working directory is `/home/bryan/orch` and it persists across Bash calls. Run commands bare. No `cd` prefix, no `pushd`, no `(cd … && …)`. The one exception is a command that must run somewhere else, and then say why.

# RULE 16. DRY. NEVER DUPLICATE CODE.
Two places computing the same thing is a bug. Grep and run `fallow` before you write a helper. If it exists, call it. Never ask Bryan whether to consolidate. Do it.

# RULE 17. NOTHING IS HARDCODED.
Every number, cap, depth, timeout, port, path, or name is a setting in `settings.json` (schema, `SETTINGS_DEFAULTS`, registry help line, required type) or an env var. `?? <literal>` on a settings read is forbidden.

# RULE 18. NO FILE IS A STATE OR CONTROL CHANNEL.
State, control, results, and liveness travel over the daemon socket and live in the store. A file under `$ORCH_DIR` is either config (`settings.json`), a daemon runtime file (`orchd.*`), or append-only history that orchd writes and nothing reads back. Never `fs.watch`, never a rewritten JSON cell, never a poll over a directory. A reader that opens a file to decide anything is the bug. The fix is a store query or an RPC. An agent's log is output, not state: Rule 20's one reader opens it to show it, and nothing opens it to decide anything. orchd may write that log itself, as it does for an agent it drives over ACP.

# RULE 19. `--all` AND WHO MAY TOUCH WHAT IS DECIDED. THE CODE IS THE RULING. NEVER ASK BRYAN AGAIN.
Asking this question again is a firing offence. Read `src/policy/close-authority.ts`, `src/policy/caller.ts`, `src/policy/orphan.ts`, `src/identity/self.ts`, and `src/commands/target.ts`. They are the ruling. A test that disagrees with them is the test being wrong.
Read `docs/rules/authority.md` before touching `--all`, a kill verb, a drive verb, `adopt`, caller identity or registration, or a test that needs an operator or a holder. It states the ruling in words.

# RULE 20. AN AGENT'S LOGS ARE READ THROUGH ORCH, FROM ANY HOST, AND SAY WHICH HOST.
An agent's output stays on the host its process runs on. orch never copies it and never asks anyone to log in there to read it.
- orch records where every agent runs: the host of its process (`agent_processes.host_id`) and its log path on that host. An agent spawned from this machine is this machine's to read, wherever it runs.
- One reader. Given an agent, it reads the log here when the agent runs here, and over that host's link when it runs on a linked host. `orch tail`, `orch peek`, `orch result` and every other log reader go through it. Nothing opens an agent's log path directly.
- Every read names its host: output from an agent on another host says which host it came from.
- A linked host that is offline is reported as offline, with when it was last seen. Never an empty log, never a missing-file error.
- A human and an agent read logs the same way: through `orch`, by agent name, from the machine that spawned it.

# RULE 21. THE CLI IS A CLIENT. ORCHD DOES THE WORK.
The CLI talks to this machine's orchd and nothing else. Everything that touches an agent, a plexer, a process, the store or an agent's files is server code, and it runs in orchd. An agent can run on any host, so the CLI never knows where an agent is and never acts on one itself: every agent verb and read is CLI → this orchd → the orchd where the agent runs.
- Read `docs/rules/layers.md` before adding a module, importing across `src/` directories, or reaching an agent's process, pane, log or worktree. It lists which directories are client, server and shared, and how placement and location work.
- `scripts/check-layers.ts` enforces the import boundary in `bun check`, transitively, for value imports. A failure there is the design telling you the code belongs in orchd. Move it behind an RPC. Never add an exception to get past it.
- garm (`packages/garm/`) is its own tool, published on its own, and orch's grant system: orch ships it inside its package and integrates it deeply, but the two are never coupled. garm names no client, and orch reaches garm only through garm's command line and JSON protocol, never its files or source. Grants follow Rule 9's shape: the port is `Guard` in `src/types/grants.ts`, each layer is one adapter under `src/grants/` (`orch/` is orch's own grants, level 1; `garm/` is garm, level 2, recommended), and `src/grants/registry.ts` picks one from the human's choice, with garm winning while it holds a signer. Only the registry and the CLI's signer flow reach `src/grants/garm/`. The laws `garm_knows_no_client`, `orch_reaches_garm_through_its_protocol` and `garm_is_one_adapter` hold this. The CLI starts garm only from `src/grants/garm/terminal.ts`, to ask the human for the PIN.
- `packages/orch/layers-baseline.json` lists the loads that existed when this rule landed. It only shrinks. Never add a line to it. When you remove a load, delete its line. When it is empty, the three layers become three workspace packages and a client import of server code stops resolving.

# RULE 22. THE LAWS HOLD. THE CODE CHANGES TO MEET THEM.
`packages/orch/laws/` states what orch's code must keep true, and `packages/garm/laws/` what garm's must, as Bend laws with proofs, checked by `bun check`. Its header in `LAWS.bend` explains the layout. A failing law names what breaks it: change the code until it holds. A law changes only when Bryan changes what the code means.
Run without asking: `bun run laws`, `bun scripts/laws/facts.ts <topic>`, `cargo run --example facts` in `packages/garm/`, and `bend` on a file in either `laws/` (with `--verdict`, or `bend guide` and `bend base` to read). Each extractor writes only `laws/*Facts.bend` and a temp store it deletes.

# RULE 23. GO PORT: THE LIST, THE WORK, THE MARK.
The list is `go-port/todo.md`. Take the subject, fix its code in the checkout, check it, land it with `python3 go-port/factory/f.py land <cause>`, run its proof, take the next. `bun factory` shows where we are.
- The checkout stays where it is. At the office it is on the Windows disk, and there each tool (`go`, `gofmt`, `bun`) runs through PowerShell 7 on the Windows side (Rule 0.1).
- A tool that does a change at many sites is a file in the repo under `go-port/factory/programs/`.
- Nothing in the loop waits for a person.

# RULE 24. ALL CODE FOLLOWS TWO SKILLS: `quality` AND `injection`. READ BOTH BEFORE THE FIRST EDIT.
These two decide what the code becomes, in every language of this repo. No other skill stands in for them.
- `quality`: `~/.claude/skills/quality/SKILL.md`, with `LANGUAGES.md`, `GUARDS.md` and `DEEPENING.md` beside it. Find the owner, write it in the owner, check, report. The pattern comes first: no check result outranks it, and an error is never patched in place with a cast, a nil check, a shim or a suppression.
- `injection`: `~/.claude/skills/injection/SKILL.md`, with `MECHANISMS.md`, `LIFETIMES.md` and `LANGUAGES.md` beside it. A component receives what it uses through its signature, the consumer shapes the contract, and one root builds everything. A `deps` object only hides the shape.
Read both files at the start of each session that edits code, and work each change by their steps. The reply for a change ends as `quality` step 4 says: the owner, the checks with their output, the Done-check rows.
