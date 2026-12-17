# W1 status survey: read-only lookups

Every task is read-only. Each task writes exactly one report file in `codebase-review/status/`.
Context files: `codebase-review/REVIEW.md`, `codebase-review/BUGS.md`, `codebase-review/plan/`,
`codebase-review/status/git-status.txt` (uncommitted files), `codebase-review/status/git-log.txt`.
TypeScript build: `packages/orch`. Go port: `packages/orch-go`.

Status words, one per item: `done` (the code shows the end state), `partial` (some of it),
`open` (not started), `unknown` (cannot tell from the code; say why). Every `done` or `partial`
cites the evidence as `path:line`.

## T1 Review phases: what is done
Question: for each item in `codebase-review/REVIEW.md` section "The task list" (Phase 0 to
Phase 8), what is its status in the code now?
Read each item, then read the code it names to judge it.
Write `codebase-review/status/phases.md`: one table per phase, columns
`item | status | evidence (path:line) | what is left (one line)`. End with a list of the open and
partial items in the order REVIEW.md gives for the work.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Bug list: what is fixed
Question: for each of the 31 bugs in `codebase-review/BUGS.md` (B1 onward), is it fixed in the
code now?
For each bug, read the file and line it names, and the "Done when" line. A bug is `done` only
when the cause is gone and the test it names exists.
Write `codebase-review/status/bugs.md`: one table, columns
`bug | build (Go/TS/both) | status | evidence (path:line) | what is left (one line)`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Wave plans: what landed
Question: for each wave file in `codebase-review/plan/` (W1 to W11, every task section), did the
task land in the code, and is it in a commit or only in the uncommitted files?
Use `codebase-review/plan/plan.md` for the order. Use `git-status.txt` for the uncommitted files
and `git-log.txt` for the commits.
Write `codebase-review/status/waves.md`: one table per wave file, columns
`task | status | committed or uncommitted | evidence (path:line) | what is left (one line)`.
Then list each uncommitted file in `git-status.txt` that no wave task explains.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Go parity: what orch-go lacks
Question: which commands, flags, settings keys and outputs of the TypeScript CLI
(`packages/orch/src/commands`, `packages/orch/src/settings`, `packages/orch/src/cli`) does the Go
port (`packages/orch-go/internal/commands`, `internal/settings`, `internal/cli`) lack or do
differently?
Compare verb by verb: the verb list, each verb's flags, each settings key. One known lead: the
last commit deleted the `models.preferred` setting, and `orch-go settings` still prints it. Find
where Go still has it, and where TypeScript removed it.
Also list each place where the Go port copies a TypeScript shape in place of idiomatic Go
(TS-style union structs, TS names, ported helper files with no Go reason), as `path:line`.
Write `codebase-review/status/parity.md`: sections "Missing in Go", "Different in Go",
"TS shape in Go". Each line: `verb or key | TS path:line | Go path:line | the difference`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T5 Go parity: handler output and the js helper
Question 1: for each read-only verb (`status`, `settings`, `result`, `peek`, `questions`, `whoami`,
`orchs`, `host`, `queue`, `models`, `events`, `help`), does the Go handler print the same lines as
the TypeScript handler for the same state? Compare the render code: column order, headers, empty
cases, map key order, error text, exit codes. One known lead: for a map value, `orch settings`
prints `models.allowed` keys as `pi` then `claude`, and `orch-go settings` prints `claude` then `pi`.
Question 2: `packages/orch-go/internal/js` is imported by about 103 Go files. List each exported
function in `internal/js`, its caller count, and the Go standard-library call that replaces it
(or "none: keeps a needed JS rule", with the rule).
Write `codebase-review/status/parity-output.md`: section "Output differences", one line each
`verb | TS path:line | Go path:line | the difference`; section "internal/js", one table
`function | callers | replacement`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T6 Waves W3 to W7: each named site
Question: for each site that `codebase-review/plan/W3-p32-go.md`, `W3-p32-verbs.md`,
`W4-p32-env.md`, `W5-p32-ctx-env.md`, `W5-p32-ctx-retry.md` and `W7-p32-root-go.md` name (a file,
a function, a call), does the code now show the end state that the task gives?
Read each task section, then read each named site in the code.
Write `codebase-review/status/waves-w3-w7.md`: one table per wave file, columns
`task | site (path:line) | done or not | what is left (one exact edit)`. End with the count of
sites done and not done per wave file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T7 Waves W8 to W11: each named site
Question: for each site that `codebase-review/plan/W8-p32-ts.md`, `W9-env-go.md`,
`W10-ts-clock.md`, `W10-ts-clock-d1.md` and `W11-go-last.md` name, does the code now show the end
state that the task gives?
Read each task section, then read each named site in the code.
Write `codebase-review/status/waves-w8-w11.md`: one table per wave file, columns
`task | site (path:line) | done or not | what is left (one exact edit)`. End with the count of
sites done and not done per wave file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T8 Guards and the Phase 4 and Phase 8 facts
Question 1: for each guard baseline (`packages/orch-go/*-baseline.json`,
`packages/orch/*-baseline.json`) and allow list (`packages/orch/machine-allowed.json`,
`packages/orch-go/lint-baseline.json`), how many entries are left, and in which files?
Question 2: give the facts for REVIEW.md Phase 4 and Phase 8:
- the count of `index.go` files and of hyphenated `.go` file names in `packages/orch-go`;
- if `internal/util`, `internal/shared` and `internal/types` still exist, with their file counts;
- the count of exported Go names that end in `Id` (in place of `ID`);
- the count of package-level `var` maps and slices outside tests;
- if `orch.db`, `errors.md` and `packages/orch-go/xt.py` still exist, and if `.gitignore` names them.
Write `codebase-review/status/guards.md`: section "Baselines", one table
`file | entries | files named`; section "Phase 4 and 8 facts", one line per fact with the count
and three example `path:line`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T9 Parity check coverage
Question: which read-only commands and output forms does `packages/orch/test/cli-parity.ts` not
run, and what makes the `help` text of the two builds come from different sources?
Compare its `COMMANDS` list with every read-only verb and every `--json` form in
`packages/orch/src/commands/registry.ts`. For `help`, compare the TypeScript source
(`packages/orch/src/commands/help.ts`, `registry.ts:39-48`) with the Go source
(`packages/orch-go/internal/cli/doc.go`) and name the files each one reads.
Write `codebase-review/status/parity-coverage.md`: section "Not covered", one line each
`verb and form | registry path:line`; section "help sources", one line per source file per build.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
