Read first: packages/orch/test/smoke.sh, packages/orch/test/smoke-seed.ts, codebase-review/REVIEW.md section "Phase 2". Goal: one check runs every read-only command with the TypeScript orch and with orch-go on one seeded ORCH_DIR, and fails on any difference.

## T1 Replace smoke.sh with smoke.ts, a golden and parity check
Create packages/orch/test/smoke.ts (Bun, runs on Linux and Windows). It replaces smoke.sh and keeps its golden check. Steps, in this order:
1. `const ROOT` = packages/orch (from `import.meta.dir`), `GO_MODULE` = packages/orch-go, `GOLDEN_DIR` = `ROOT/test/golden`, `UPDATE = process.env.UPDATE === "1"`, `AGENT_ID = "smoke00001"`, `EXE = process.platform === "win32" ? ".exe" : ""`.
2. `TMP = mkdtempSync(join(tmpdir(), "orch-smoke-"))`; `FIXTURE = join(TMP, "orch")`; create it; write `FIXTURE/settings.json` with exactly `{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}}`.
3. Child env: a copy of `process.env` without every key that starts with `ORCH_`, and without `HERDR_ENV HERDR_SOCKET_PATH TMUX PI_CODING_AGENT PI_SESSION_ID OMP_SESSION_ID CODEX_PID CLAUDECODE CLAUDE_CODE_SESSION_ID CLAUDE_PID`; then set `ORCH_DIR = FIXTURE`. Every child below gets this env.
4. Seed: `bun ROOT/test/smoke-seed.ts AGENT_ID String(process.pid)`. Non-zero exit: print its stderr and exit 1.
5. Build Go: `go build -o join(TMP, "bin") ./cmd/orch ./cmd/orchd` with cwd GO_MODULE. Non-zero exit: print stderr and exit 1. The Go CLI is `join(TMP, "bin", "orch" + EXE)`.
6. `const COMMANDS: ReadonlyArray<readonly [string, readonly string[]]>` = status.json `status --json`, status.txt `status`, help.txt `help`, panes.txt `panes`, tabs.txt `tabs`, runs.json `runs --json`, result.json `result smoke00001 --json`, review-list.json `review list --json`, queue-list.json `queue list --json`, space-list.txt `space list`, questions.txt `questions`, settings.txt `settings`.
7. `sanitize(text)`: port the sed rules of smoke.sh one for one (pid, the timestamp keys, `$<n>`, cost, the memory line, ages). The ORCH_DIR rule replaces FIXTURE in its raw form and in its JSON-escaped form (`JSON.stringify(FIXTURE).slice(1, -1)`) with `<ORCH_DIR>`.
8. TypeScript pass: run `bun ROOT/bin/orch.ts daemon start`; for each command run `bun ROOT/bin/orch.ts <args>`; a non-zero exit is a failure line `FAIL ts <name>: exited <code>` plus its stderr; else sanitize stdout, keep it in `tsOut[name]`, and compare with `GOLDEN_DIR/<name>`: with UPDATE write the golden and print `UPDATED <name>`; else equal prints `PASS ts <name>`, different prints the diff and `FAIL ts <name>: golden mismatch`. Then `daemon stop --yes`.
9. Go pass: the same with the Go CLI (`daemon start`, each command, `daemon stop --yes`), but compare each sanitized stdout with `tsOut[name]`, never with a golden: `PASS go <name>` or the diff and `FAIL go <name>: differs from orch`. A Go non-zero exit is `FAIL go <name>: exited <code>`.
10. Diff: write both texts to files under TMP and run `git diff --no-index --no-color -- <expected> <actual>`; print its stdout.
11. A `finally` stops both daemons (ignore their exit) and removes TMP. Exit 1 when any line was FAIL, and print `FAIL smoke: <n> failed`; else print `PASS smoke`.
Keep each function to one job and cyclomatic 12 or less: `childEnv`, `seed`, `buildGo`, `sanitize`, `runPass`, `diffText`, `main`.
Delete packages/orch/test/smoke.sh.
Edit package.json (repo root):
- Add the script `"smoke": "bun packages/orch/test/smoke.ts"`.
- Add `smoke` to the list in the `check` script, after `check:go`.
Edit .fallowrc.json:
- Beside the entry `"packages/orch/test/smoke-seed.ts"` (L10) add `"packages/orch/test/smoke.ts"`.
Then run `UPDATE=1 bun packages/orch/test/smoke.ts` once from the repo root: it creates test/golden/settings.txt. Then run `bun packages/orch/test/smoke.ts` and copy every `FAIL` line into your report. Go differences are expected (settings numbers, status cwd); a TypeScript golden mismatch is not.
Verify: bunx oxlint -c packages/orch/.oxlintrc.json packages/orch/test/smoke.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>". After it, the FAIL lines of the last run.
