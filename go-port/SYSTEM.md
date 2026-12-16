# The system: how this repo eats a codebase problem

Read this before any work on a list of codebase problems. The list is `go-port/todo.md`. The tool is `go-port/factory/f.py`. The page is `bun factory`.

The system takes one fundamental problem, decides the one fix at its shared point, and gives it one owner that works it in small verified tasks until its number is at the goal. Each landing is one commit, and the numbers only go down.

## The hill

- A **problem** (a cause) is one design fault with a number: a count that a guard prints, and a goal. Example: "An optional is not a pointer: 538 pointer fields, goal 0".
- The **guide** for each fix, in each language, is two skills: `quality` and `injection`. They decide what the code becomes. A check result never outranks the pattern. The skills `codebase-design` and `principle-type-system-discipline` are the originals of those two: extra reading, not a second guide. The fix is written as the language's experts write it.
- **Work is tracked in git, always.** Each edit is made in the checkout, or in a git worktree when a second problem must run at the same time. Nothing lives in a temp dir, a scratchpad or a copy of the repo: a file that is not in the repo does not exist on the other machine.
- **Whoever is at the problem does the code work.** Read the code, edit it in the checkout, check it, land it. No role stands between a problem and its fix.
- The Go side does the same job as the TypeScript side with idiomatic Go; it is not a copy.
- The **hill** is the list of problems with their numbers. Progress is a number that fell in the checkout after a commit. Nothing else is progress: not a plan, not a tool, not a document, not edits that are not committed.

## Tools

**Pick the fastest correct tool for each task.** A mechanical change over many sites is one scripted rewrite (`sed`, `gofmt -r`, a small rewrite program in `go-port/factory/programs/<cause>/`), then one check. A change that needs judgment is a direct edit. A helper agent is for work that splits into parts that do not touch: a means, never a requirement.

## The lesson of `optionals`: change the type one time, with a program

A problem whose fix is "this type becomes that type" is ONE scripted rewrite by type information, for the whole module, in one pass. It is not hand edits, and it is not helpers that chase compiler errors.

- What happened: 435 pointer fields stood still for hours. Three owners changed fields by hand; each fix showed the next 10 compiler errors, each rebase gave conflicts, and no round landed. One program (`go/packages` with type information: change the field type, then change each use by its type) changed 473 fields and 1300 uses in 12 seconds.
- The order for each problem of this kind (`optionals`, `named-ids`, `sum-types`, `ireturn`, `testpackage`, `exported`): (1) decide the shape; (2) write the rewrite program first, as a file in the repo below `go-port/factory/programs/<cause>/`, never in a temp dir; test it on a copy, make it safe to run two times; (3) run it in the place of work; (4) only the sites that the program cannot decide go to helpers, split by package, all at one time; (5) one check, the tests of the changed packages one time, one landing. After a rebase, run the program again in place of a hand merge.
- A count that falls is not a landing: the page shows "fixed, not committed" until the tree compiles, the tests pass and the gate commits it.

## The two loops

**Outer loop: one problem, one owner, until it is closed.**

1. **Find the fundamental fix.** Count the sites by package and by source. Find the shared point that makes the most sites: a generator, one type, one seam, one interface. The fix is the one that removes the most code and makes the wrong state impossible. A problem with 500 sites has 1 to 3 causes, not 500.
2. **Write the decision down before any agent starts.** One table, `go-port/factory/sites/<problem>.tsv`: one row per site group, with its decision and its owner. A site that stays has a row with the reason. The tool refuses a cell for a problem that has no table.
3. **One owner.** One agent owns the problem, in one place of work, and does not stop before the number is at the goal.
4. **Rounds.** The owner fixes the shared point first (the generator, the type), then the code that follows from it. Each round that compiles and passes its tests lands through the gate: one commit. The first round lands as early as possible. Work that does not land in 30 minutes is at risk: only a commit holds it.
5. **Close.** The proof of the problem passes in the checkout. Each place where the same fault lives outside the measure goes on the list as its own problem. A goal changes only with a row per site that stays and its reason.

**Inner loop: one small task, one fast check.**

1. A task is one group of files with one decision. Each file has one helper. A helper is a haiku agent: it edits the files that the owner gives it, with exact instructions, and runs nothing.
2. After each chunk, the owner runs the quick check one time: `f.py check <cause> <package>` (for example `internal/store`; with no package, each package edited since the last clean quick check). It builds those packages and runs the parser guards (habits, dupes, parity table) against their baselines, in about 2 seconds, and prints only the findings, each with its FIX line. A check on files that did not change since its last clean run answers at once.
3. Fix, check again, move on. Tests of only the packages of the task run through `f.py run <cause> packages/orch-go go test ./internal/<package>/...`. A failure goes back to the helper with its lines. Nobody runs vet or lint over and over: `land` runs them one time, and the gate stays the one full check.

**The gate: the one full check.** `f.py land <cause>` runs the pre-gate, then waits for its turn at the gate and for the verdict: it prints `LANDED` or `REFUSED` with the findings and exits 0 or 1. One gate run happens at a time. A gate run refuses a change that does what no landing may do (a guard file, a grown baseline, fewer tests, a skipped test), prunes the baselines, and runs one `bun check` in the place of work. A check with a finding refuses: nothing is committed, and the baselines go back to what they were. A check that passes is one commit of the checkout, with the lowered baselines, the ledger and the page. Nothing else runs the full check, and nothing else commits.
The pre-gate is the full tier of the fast check on each changed package: build, vet, the parser guards and `typed`, at one time inside the command's cores. A finding prints with its FIX line, the ledger gets `prechecked`, and the round does not go to the gate.

**Where the work is.** The subject (the line `subject: <cause>` in `go-port/todo.md`) is worked in the checkout, on the checkout's branch: no copy, no merge. A second problem at the same time, which runs only on Bryan's order, gets a git worktree on its own branch: `f.py cell <cause>` makes it at `.orch-worktrees/factory-<cause>`, on the branch `factory/<cause>`. Its rounds are commits of that branch, `f.py rebase <cause>` is `git rebase` on the checkout's commit, and its landing is a fast-forward merge after the full check passed in the worktree. The worktree goes when the proof of its cause passes. Nothing of the factory is outside the repo: its own files (locks, logs, built guards) are in `go-port/factory/state/`, which git ignores.

The gate's check runs at normal priority and takes no cores from the budget. Each owner command (`run`, `check`, the pre-gate) runs under `nice`, takes `run_width` of the `owner_cores` (factory.json) before it starts, waits while they are taken, and says when it waited more than `wait_said_s`.

## How we track

- **`go-port/todo.md`**: the list. Each problem has its point, its proof and its measure. It holds no rules.
- **`go-port/factory/sites/<problem>.tsv`**: the decision per site group.
- **`go-port/factory/ledger.jsonl`**: each event (cell, task, landed, refused, committed). The tool writes it.
- **`bun factory`**: the page. It is `go-port/factory/report.html`, a tracked file that each landing commits. The command writes it, opens it in Chrome on the Windows side (the command `open_page` of `factory.json`), and keeps it live while it runs in Bryan's terminal, from WSL or from Windows. The percent bars and the counts are at the top. The percent is live: the tool counts the code of each place of work as the owner edits it. The bright part of a bar is committed; the dim part is fixed by the owner and waits for its landing. `python3 go-port/factory/f.py status` gives the same state as text. Each command that writes the ledger also rewrites the page in a child process it does not wait for, when the page is more than `page_age_s` old, so the page follows the work without `bun factory`.
- **What the list covers**: each cause has a `covers:` line that names the baseline counts it owns (`habits:any`, `lint:cyclop`, `twins`; `-` for none). A count above 0 in a `*-baseline.json` that no cause covers is `NOT IN THE LIST` in `f.py status`, in red on the page, and first in the Stop hook, until a cause covers it.
- **The baselines** (`packages/orch-go/*-baseline.json`): the counts. They only go down. The gate lowers them; nobody else edits them.
- **Commits**: one per landing, written by the gate. Never pushed without Bryan's word.

## Setup for a new problem

1. Add the problem to `go-port/todo.md`: `### cause: <id>` with `title:`, `point:`, `proof:` (a command that passes when the problem is closed) and `measure:`, `from:`, `to:` (a command that prints the number).
2. If no check goes red when the fault returns, add the guard first (`packages/orch-go/tools/`), with its baseline at the real count.
3. Do the investigation of outer step 1. Write `go-port/factory/sites/<id>.tsv`.
4. Before the work starts: the line `method: program <command>` (the rewrite program that changes each site) or `method: hand <reason>`. `f.py cell` refuses a cause over `program_sites` sites (factory.json) without it, and `status`, the page and the Stop hook show each open one as `NO PROGRAM`.
5. `python3 go-port/factory/f.py cell <id>` prints the place of work: the checkout when the cause is the subject, else a git worktree that it makes.
6. Give the problem to one owner with: the problem, the table, the place of work, the two loops, the rules below.
7. A reboot or another machine loses nothing that is committed. Edits that did not land stay only in the working tree of the machine that made them: this is one more reason to land early.

## Rules for an owner and its helpers

1. Edit only below `packages/` of your place of work: the checkout for the subject, your worktree for a second problem. An owner in a worktree never edits the checkout.
2. Run only the fast check, through `f.py run`. Never a whole-module test, a guard or `bun check`: the gate does that one time.
3. Fix the shared point, then follow the compile errors. Never patch an error in place with a cast, a nil check, a conversion, a `//nolint` or a renamed token.
4. Never edit `tools/`, `.golangci.yml`, a `*.gen.go` file (change the generator, then generate) or a `*-baseline.json` file. Never weaken or delete a test. A parity test keeps its answer.
5. No git command: the factory commits, rebases and merges. No build, no install, no daemon command (CLAUDE.md Rule 1).
6. Land with `f.py land <cause>`: it waits for the verdict of the round. On a refusal: fix the findings in the place of work, land again. In a worktree, on "the checkout moved below the worktree": `f.py rebase <cause>`. A real conflict stays in its file between git's markers: merge it, delete the markers, run `f.py rebase <cause>` again, check, land again.
7. The final message is short: the gate result, the number now, each site that stays with its reason.

## The lesson of optionals

Three owners changed 435 pointer fields by hand for hours. One rewrite program changed 473 fields and about 1300 uses in 12 seconds. A change at many sites is one rewrite program that the owner writes first and runs on the work copy; the hand fixes only what the program reports it cannot do.

## Banned

Each line is a method that failed here for three days. The right column says what stops it.

| Banned method | What happened | What stops it |
|---|---|---|
| Work with no decided fix: agents start on a problem before the shared point and the decision per site are written | Agents fixed small random sites; the fundamental fault stayed | `f.py cell` refuses a problem that has no `sites/<problem>.tsv` |
| Fan-out by package or by piece: many small work copies and many agents on one problem with no owner | Pieces collided, each was "behind", nothing closed | A piece name is no cause: one place of work per problem, and one owner |
| An agent runs the full check, a whole-module test or a guard per piece | Load 73 on 24 cores; a check took 5 minutes; lands timed out | `f.py run` refuses these commands; owner commands share `owner_cores`; the gate is the one full check, in batches |
| The same check two times on the same files | Wasted minutes and machine | `f.py check` answers from its last clean run when no file changed |
| Work that is not committed | Hours of edits never reached a commit, then went stale or were lost | Rounds: land the first round that compiles; the page shows each place of work and what it holds |
| Tooling, plans and documents in place of code | 75 minutes with no code in the checkout; four documents that disagreed | One system document (this file) and one list; the hook refuses a new document below `go-port/` |
| A baseline that is not the real count, or a raised baseline | The page showed wrong numbers; progress was invisible | The gate lowers each baseline at each landing; the guards refuse a raised count |
| A patch in place to make a check pass | The count stayed; the fault moved | Rule 3 above; the habit counts only go down |
| A sub agent of a model that Bryan did not allow | Usage burned | The hook refuses the call: owners are Opus on Bryan's order, helpers are haiku |
| A background process that Bryan did not start | He could not see it or stop it | The tool starts none; `bun factory` runs in his terminal |
| A type change done by hand, field by field, by an owner or by helpers | `optionals`: 435 fields stood still for hours; errors came 10 at a time; each rebase gave conflicts; nothing landed | "The lesson of `optionals`" above: one rewrite program by type information does the whole module; helpers get only what the program cannot decide |
| More agents than the subject needs | 11 owners at 15:00, then 9 agents again at 15:40 for many problems at one time: load 50 on 24 cores, each command slow for everyone, Bryan's own terminal stalled, no landing | Agents run for ONE subject. No agent for a second problem starts before the subject is committed, unless Bryan orders it. Before each start, read the load (`uptime`): above 24, start nothing |
| Helpers that build, vet or test | The same checks over and over on a full machine | A helper only edits. The owner runs one quick check after each chunk; `land` runs the full pre-check one time |
| A work copy that is a plain copy of the repo in a temp dir, with the factory's own base copies, three-way merge and `.theirs` files | `optionals`, 2026-12-15: a rebase of the plain copy gave 50 conflict files to merge by hand, after hours in which no round was a commit. The work copy and both rewrite programs sat in a temp dir on one machine (bryan-swe), outside git, where the other machine could not see them; they had to be fetched by hand | Bryan's order, 2026-12-15: nothing of the factory is in a temp dir. The subject is worked in the checkout. A git worktree on its own branch is made only when a second problem must run at the same time: its rounds are commits, a rebase is `git rebase`, a landing is a merge. `f.py` holds no copy of the repo, and a rewrite program is a file in the repo |
| A commit that mixes many things, or no commit | No trail of steps that build on each other | The gate commits each landing with its numbers |
