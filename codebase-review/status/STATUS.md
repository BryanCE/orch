# Status of the codebase review, 2026-12-17

The orch-go survey agents wrote the reports in this folder. This file lists the open work in the
order of REVIEW.md. Each line names the report that holds the sites.

## Done
- Waves W3, W5 and W7 (Go output, contexts, root clock): every named site (waves-w3-w7.md).
- Wave W4 (Go daemon environment): 17 of 18 sites (waves-w3-w7.md).
- TypeScript Services carries the machine (TS1). TypeScript orchd clock (D1, D2) (waves-w8-w11.md).
- Bugs B1 and B2 (bugs.md).
- Go guard baselines at zero: exported, dupes, habits, layers, nilfunc, oneimpl, sumswitch, twins (guards.md).
- All of this is in the uncommitted files, not in a commit.

## Open, in order
1. Phase 0, a green check: add `-race`, prove or close B31, Bryan runs `bun check`, Bryan commits.
2. P3.2 machine facts, Go: `doctor/notify.go:38,96,181,185`; `commands/agent/*` `os.Getenv` (G3);
   10 `exec.Command` sites (X1, X2); 12 environment and clock sites (X3) (waves-w3-w7.md, waves-w8-w11.md).
3. P3.2 machine facts, TypeScript: 33 files in `machine-baseline.json` (TS2 to TS5, D3, D4) (waves-w8-w11.md, guards.md).
4. Bugs: 25 open, B4 and B7 partial, B9 and B31 unknown (bugs.md).
5. P2.1 parity check: 29 read-only commands and forms that `cli-parity.ts` does not run (parity-coverage.md).
   Known differences it will catch: `settings` map key order (B4), `whoami` empty optional values (parity-output.md).
6. P3.1 swallowed errors (B12 to B14, B22 to B26) and P3.3 lifetimes (phases.md, bugs.md).
7. Phase 4, Go that is Go: delete `internal/util` (25 files), `internal/shared` (39), `internal/types` (53);
   rename 14 `index.go` files and the hyphenated files; rename 30 `Id` names to `ID`; remove 79 package
   globals; replace `js.Copy` and `js.Convert`; `cli/spec.go` flag unions. Go owns its copy of help, skills and the
   toast script; the apigen copy step is deleted (done: codebase-review/fix/W1-fix.md T1) (guards.md, parity.md, parity-output.md).
8. Phase 5 owners, Phase 6 tests, Phase 7 guards: Go `lint-baseline.json` 18 packages, `floatverb` 2,
   TypeScript `blocking` 9, `layers` 4; `fallow:health` in the check; the banned-name guard (phases.md, guards.md).
9. Phase 8: `.gitignore` for `orch.db` and `errors.md`; delete `packages/orch-go/xt.py`; stale docs (guards.md).
