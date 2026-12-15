# The system: how this repo eats a codebase problem

Read this before any work on a list of codebase problems. The list is `go-port/todo.md`. The tool is `go-port/factory/f.py`. The page is `bun factory`.

The system takes one fundamental problem, decides the one fix at its shared point, and gives it one owner that works it in small verified tasks until its number is at the goal. Each landing is one commit, and the numbers only go down.

## The hill

- A **problem** (a cause) is one design fault with a number: a count that a guard prints, and a goal. Example: "An optional is not a pointer: 538 pointer fields, goal 0".
- The **guide** for each fix, in each language, is two skills: `quality` and `injection`. They decide what the code becomes. A check result never outranks the pattern. The skills `codebase-design` and `principle-type-system-discipline` are the originals of those two: extra reading, not a second guide. The fix is written as the language's experts write it.
- **The lead never waits and stays free to talk.** While owners work, the lead reads each gate refusal and sends the owner the finding, runs `f.py gate` when a cell waits and no gate run is in progress, and opens the next problem of the hill. A job that takes the lead more than a minute goes to a sub agent. The lead answers its own questions from the skills and the code, and asks Bryan only for a thing that only he can give. A report that says "each problem has an owner, I wait" is banned. The Go side does the same job as the TypeScript side with idiomatic Go; it is not a copy.
- The **hill** is the list of problems with their numbers. Progress is a number that fell in the checkout after a commit. Nothing else is progress: not a plan, not a tool, not a document, not edits in a cell.

## Three loops, three roles

This is the software life cycle, split over agents. Each loop is slower than the one inside it, and each has one job.

| Loop | Who | Its job | Its check |
|---|---|---|---|
| Inner | haiku helpers | One small task with exact instructions: a few files, one decision | `f.py check <cell> <package>`: about a second, after each small edit |
| Outer | one Opus owner per problem | Splits its problem into small verifiable tasks, directs the helpers, verifies one time after each chunk, lands and commits each chunk, and keeps small things from piling up into a blockage | The gate: one full check per landing, one commit |
| Outer-outer | the lead | The slowest loop. Keeps each owner on the whole system and on the skills `quality` and `injection`: reads what landed, finds where an owner fixes a symptom or drifts from the design, and corrects it. Opens the next problem. Removes what stalls the loops | The numbers of the hill and the landed diffs |

**The owner picks the fastest correct tool for each task.** A mechanical change over many sites is one scripted rewrite (`sed`, `gofmt -r`, a small rewrite program), then one check. A change that needs judgment is a direct edit by the owner. Helpers are for work that splits into parts that do not touch: they are a means, never a requirement. Speed and correctness decide.

The lead does no code work and no long job: that goes to an Opus agent. The sections below give the detail of the outer and the inner loop.

## The lesson of `optionals`: change the type one time, with a program

A problem whose fix is "this type becomes that type" is ONE scripted rewrite by type information, for the whole module, in one pass. It is not hand edits, and it is not helpers that chase compiler errors.

- What happened: 435 pointer fields stood still for hours. Three owners changed fields by hand; each fix showed the next 10 compiler errors, each rebase gave conflicts, and no round landed. One program (`go/packages` with type information: change the field type, then change each use by its type) changed 473 fields and 1300 uses in 12 seconds.
- The order for each problem of this kind (`optionals`, `named-ids`, `sum-types`, `ireturn`, `testpackage`, `exported`): (1) decide the shape; (2) write the rewrite program first, test it on a copy, make it safe to run two times; (3) run it on the work copy; (4) only the sites that the program cannot decide go to helpers, split by package, all at one time; (5) one check, the tests of the changed packages one time, one landing. After a rebase, run the program again in place of a hand merge.
- The first question of the lead for a new problem: "which program does this change?" If the answer is "none, by hand", the lead asks again before it starts an owner.
- A count that falls is not a landing: the page shows "fixed, not committed" until the tree compiles, the tests pass and the gate commits it.

## The two loops

**Outer loop: one problem, one owner, until it is closed.**

1. **Find the fundamental fix.** Count the sites by package and by source. Find the shared point that makes the most sites: a generator, one type, one seam, one interface. The fix is the one that removes the most code and makes the wrong state impossible. A problem with 500 sites has 1 to 3 causes, not 500.
2. **Write the decision down before any agent starts.** One table, `go-port/factory/sites/<problem>.tsv`: one row per site group, with its decision and its owner. A site that stays has a row with the reason. The tool refuses a cell for a problem that has no table.
3. **One owner.** One agent owns the problem and nothing else, in one cell. It does not stop before the number is at the goal. The owner is an Opus agent, on Bryan's order. The lead does not own a large problem; the lead keeps each problem owned and the gate moving.
4. **Rounds.** The owner fixes the shared point first (the generator, the type), then the code that follows from it. Each round that compiles and passes its tests lands through the gate: one commit. The first round lands as early as possible. Work that does not land in 30 minutes is at risk: the checkout moves below it.
5. **Close.** The proof of the problem passes in the checkout. The owner reports each place where the same fault lives outside the measure. The lead adds that to the list as its own problem with its table, and gives it to an owner. A goal changes only with a row per site that stays and its reason.

**Inner loop: one small task, one fast check.**

1. A task is one group of files with one decision. Each file has one helper. A helper is a haiku agent: it edits the files that the owner gives it, with exact instructions, and runs nothing.
2. After each chunk, the owner runs the quick check one time: `f.py check <cell> <package>` (for example `internal/store`; with no package, each package edited since the last clean quick check). It builds those packages and runs the parser guards (habits, dupes, parity table) against their baselines, in about 2 seconds, and prints only the findings, each with its FIX line. A check on files that did not change since its last clean run answers at once.
3. Fix, check again, move on. Tests of only the packages of the task run through `f.py run <cell> packages/orch-go go test ./internal/<package>/...`. A failure goes back to the helper with its lines. Nobody runs vet or lint over and over: `land` runs them one time, and the gate stays the one full check.

**The gate: the one full check.** `f.py land <cell>` puts a cell in the line and waits for the verdict of that piece: it prints `LANDED` or `REFUSED` with the findings and exits 0 or 1. While no process runs the gate, the waiting `land` runs it; while one runs, it only watches and says each 30 seconds how many pieces are before it. A gate run takes each piece that waits when it starts, runs one `bun check` for them together, splits them on a failure, lands each piece that adds no finding, lowers each baseline to the real count, and commits. `f.py gate` runs one when none runs, and never queues behind one. Nothing else runs the full check, and nothing else commits.
Before `land` writes the ticket, it runs the pre-gate one time: a file that both the checkout and the cell changed is merged three ways (`diff3`, against the cell's base under the factory root), and only a real conflict refuses (fix: `f.py rebase <cell>`). Then the full tier of the check on each changed package: build, vet, the parser guards and `typed`, at one time inside the command's cores. A finding prints with its FIX line, the ledger gets `prechecked`, and the cell does not enter the line. The pre-gate is an early answer; the gate's full check stays the authority, and it merges a piece that is behind the same way.
The gate's check runs at normal priority and takes no cores from the budget. Each owner command (`run`, `check`, the pre-gate) runs under `nice`, takes `run_width` of the `owner_cores` (factory.json) before it starts, waits while they are taken, and says when it waited more than `wait_said_s`.

## How we track

- **`go-port/todo.md`**: the list. Each problem has its point, its proof and its measure. It holds no rules.
- **`go-port/factory/sites/<problem>.tsv`**: the decision per site group.
- **`go-port/factory/ledger.jsonl`**: each event (cell, task, landed, refused, committed). The tool writes it.
- **`bun factory`**: the page, live while the command runs in Bryan's terminal. The percent bars and the counts are at the top. The percent is live: the tool counts the code of each cell as the owner edits it. The bright part of a bar is in the checkout (committed); the dim part is fixed in a cell and waits for its landing. `python3 go-port/factory/f.py status` gives the same state as text. Each command that writes the ledger also rewrites the page in a child process it does not wait for, when the page is more than `page_age_s` old, so the page follows the work without `bun factory`.
- **What the list covers**: each cause has a `covers:` line that names the baseline counts it owns (`habits:any`, `lint:cyclop`, `twins`; `-` for none). A count above 0 in a `*-baseline.json` that no cause covers is `NOT IN THE LIST` in `f.py status`, in red on the page, and first in the Stop hook, until a cause covers it.
- **The baselines** (`packages/orch-go/*-baseline.json`): the counts. They only go down. The gate lowers them; nobody else edits them.
- **Commits**: one per landing, written by the gate. Never pushed without Bryan's word.

## Setup for a new problem

1. Add the problem to `go-port/todo.md`: `### cause: <id>` with `title:`, `point:`, `proof:` (a command that passes when the problem is closed) and `measure:`, `from:`, `to:` (a command that prints the number).
2. If no check goes red when the fault returns, add the guard first (`packages/orch-go/tools/`), with its baseline at the real count.
3. Do the investigation of outer step 1. Write `go-port/factory/sites/<id>.tsv`.
4. Before the work copy: the line `method: program <command>` (the rewrite program that changes each site) or `method: hand <reason>`. `f.py cell` refuses a cause over `program_sites` sites (factory.json) without it, and `status`, the page and the Stop hook show each open one as `NO PROGRAM`.
5. `python3 go-port/factory/f.py cell <id>` makes the cell: a plain copy of the repo on the Linux disk, not a git worktree.
6. Give the problem to one owner with: the problem, the table, the cell, the two loops, the rules below.
7. If the root of the factory (`root` in `go-port/factory/factory.json`) is gone after a reboot, `f.py status` builds it again from the checkout. Cells that did not land are lost: this is one more reason to land early.

## Rules for an owner and its helpers

1. Edit only below `<cell>/packages/`. Never edit the checkout.
2. Run only the fast check, through `f.py run`. Never a whole-module test, a guard or `bun check`: the gate does that one time.
3. Fix the shared point, then follow the compile errors. Never patch an error in place with a cast, a nil check, a conversion, a `//nolint` or a renamed token.
4. Never edit `tools/`, `.golangci.yml`, a `*.gen.go` file (change the generator, then generate) or a `*-baseline.json` file. Never weaken or delete a test. A parity test keeps its answer.
5. No git command. No build, no install, no daemon command (CLAUDE.md Rule 1).
6. Land with `f.py land <cell>`: it waits for the verdict of the piece; no `f.py gate` after it. On "the checkout changed below the cell": `f.py rebase <cell>`. It saves the cell first (`<root>/backups/<cell>-<HHMMSS>`, the last 3), takes the checkout's copy only of a file that equals the cell's base, merges each edited file three ways, and on a real conflict keeps your copy and puts the checkout's beside it as `<file>.theirs`: merge it into yours, delete the `.theirs` copy, rebase again, check, land again. Nothing lands or rebases while a `.theirs` copy waits. On new findings: fix them in the cell, land again.
7. The final message is short: the gate result, the number now, each site that stays with its reason.

## The lesson of optionals

Three owners changed 435 pointer fields by hand for hours. One rewrite program changed 473 fields and about 1300 uses in 12 seconds. A change at many sites is one rewrite program that the owner writes first and runs on the work copy; the hand fixes only what the program reports it cannot do.

## Banned

Each line is a method that failed here for three days. The right column says what stops it.

| Banned method | What happened | What stops it |
|---|---|---|
| Work with no decided fix: agents start on a problem before the shared point and the decision per site are written | Agents fixed small random sites; the fundamental fault stayed | `f.py cell` refuses a problem that has no `sites/<problem>.tsv` |
| Fan-out by package or by piece: many small cells and many agents on one problem with no owner | Pieces collided, each was "behind", nothing closed | `f.py cell` refuses a piece name: one cell per problem, named for the problem; one owner |
| Many problems in work with no owner each | The lead lost track; the same percent for days | The Stop hook blocks the end of a turn while a problem has no owner; the page shows each cell and its last edit |
| An agent or the lead runs the full check, a whole-module test or a guard per piece | Load 73 on 24 cores; a check took 5 minutes; lands timed out | `f.py run` refuses these commands; owner commands share `owner_cores`; the gate is the one full check, in batches |
| The same check two times on the same files | Wasted minutes and machine | `f.py check` answers from its last clean run when no file changed |
| Work that stays in a cell | Hours of edits never reached the checkout, then went stale | Rounds: land the first round that compiles; the page shows each cell that did not land |
| Tooling, plans and documents in place of code | 75 minutes with no code in the checkout; four documents that disagreed | One system document (this file) and one list; the hook refuses a new document below `go-port/` |
| A baseline that is not the real count, or a raised baseline | The page showed wrong numbers; progress was invisible | The gate lowers each baseline at each landing; the guards refuse a raised count |
| A patch in place to make a check pass | The count stayed; the fault moved | Rule 3 above; the habit counts only go down |
| The lead edits `packages/` in the checkout | Changes with no check | The hook refuses the edit; `land` is the one way in |
| A sub agent of a model that Bryan did not allow | Usage burned | The hook refuses the call: owners are Opus on Bryan's order, helpers are haiku |
| A background process that Bryan did not start | He could not see it or stop it | The tool starts none; `bun factory` runs in his terminal |
| The lead reads the same source again, or plans again, when the system is written | Days of circles | This file is the system. Open it, then work the next step of the loop |
| The lead stops to wait for owners, sends a status in place of work, or runs a long job itself | Idle capacity; Bryan had to push each step and could not talk to the lead | "The lead never waits and stays free to talk" above; the Stop hook says the next step |
| A type change done by hand, field by field, by an owner or by helpers | `optionals`: 435 fields stood still for hours; errors came 10 at a time; each rebase gave conflicts; nothing landed | "The lesson of `optionals`" above: one rewrite program by type information does the whole module; helpers get only what the program cannot decide |
| More agents than the subject needs | 11 owners at 15:00, then 9 agents again at 15:40 for many problems at one time: load 50 on 24 cores, each command slow for everyone, Bryan's own terminal stalled, no landing | The lead runs agents for ONE subject: its owner, the owner's helpers, and at most one more agent for the factory script. No agent for a second problem starts before the subject is committed. The one exception: when Bryan orders an agent on a problem, the lead starts it at once. Before each start the lead reads the load (`uptime`): above 24 it starts nothing |
| Helpers that build, vet or test | The same checks over and over on a full machine | A helper only edits. The owner runs one quick check after each chunk; `land` runs the full pre-check one time |
| A work copy that is a plain copy of the repo, with the factory's own base copies, three-way merge and `.theirs` files | `optionals`, 2026-12-15: a rebase of the plain copy gave 50 conflict files to merge by hand, after hours in which no round was a commit | Bryan's order, 2026-12-15 16:00: a work copy is a git worktree on its own branch. Rounds are commits, a rebase is `git rebase`, a landing is a merge. `f.py cell` makes only a worktree; the `optionals` copy is the last plain copy |
| A commit that mixes many things, or no commit | No trail of steps that build on each other | The gate commits each landing with its numbers |
