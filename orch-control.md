# Orch control: what gets agents to do the job

Notes from real runs with orch-go. Each rule comes from a task that failed or worked. Add to this
file after each wave: what the task said, what came back, and the rule it teaches.

## Rules

1. **One closed question per site, not one judgment per area.** "What is the status of each item
   in Phase 1 to 8" came back as `partial` / `open` with "fix the reported cause". "For B12, is
   the error still swallowed at `store/connection.go:230`" came back with exact evidence. List
   the sites first (myself, or a lookup whose only job is the site list), then send a check per
   site list.
2. **No soft answer words.** `partial` and `unknown` let an agent skip the work. Allow only
   `done` (with `path:line`) or `not done` (with the one exact edit that is left). If the agent
   cannot tell, it names the fact it lacks.
3. **Give the agent the tools the question needs.** A `--read-only` agent has no shell. It cannot
   tell what git tracks or what a build prints. It guessed that `orch.db` is tracked because the
   file exists. Questions about git, builds or tests go to an agent with a shell, or I put the
   command output in a `--with` file.
   Counts too: a read-only agent could not count the hyphenated `.go` files ("unknown"), and its
   baseline counts did not agree with a script. Give a count task to an agent with a shell.
4. **Ask only what the input data can answer.** "Committed or uncommitted, per task" with only a
   `git status` snapshot: the agent cannot map a file to a task, so it wrote "unknown" for every
   row. Give it `git diff` per file, or drop the question.
5. **One scope per task.** "Compare verbs, flags, settings keys and output" came back with the
   cheap part done (the shared catalogue) and "output not compared". Output comparison was its
   own task (T5), and that one came back with real differences.
6. **A known lead makes a better answer.** Tasks that named one concrete example (the
   `models.allowed` key order) came back with the cause and the file. Put one real example in
   each lookup.
7. **A source doc with "Done when" lines makes a precise report.** The bug check (BUGS.md, each
   bug with file, line and "Done when") was the best report of the wave. To check a plan, give
   each plan item a "Done when" line first.
8. **Check every fact in the task before sending it.** I named the parity file `smoke.ts` from
   an old plan. The real file is `cli-parity.ts`. A wrong name in a task becomes a wrong finding.
9. **Size: about 30 sites per agent.** A whole wave folder (W1 to W11) for one agent came back
   shallow. Split by wave file.
10. **Say "one row per site" and define a site as one `path:line`.** "One table, columns task |
    site | done | edit" came back with one row per task, five sites in one cell and a generic edit
    ("thread from callers"). The row shape must make a row per site the only fit, and the edit
    column must name the new parameter and the caller that passes it.
11. **A vague report goes back as a narrower task. I do not do the check myself.** The agents do
    all reads and checks. I design the tasks and read the reports.

## Tasks that came back exact

- Bug check: BUGS.md gives each bug a file, a line and a "Done when" line.
- Waves W3 to W7 site check: "for each site the wave file names, does the code show the end
  state". The wave files list the sites, so the agent made one row per site.
- Parity check coverage: "compare the `COMMANDS` list in `cli-parity.ts` with every read-only verb
  and `--json` form in `registry.ts`". Two closed lists to compare made a complete, exact answer.

## What worked in orch-go

- `orch-go spawn a b c d --tab t --read-only --out <dir> --with <file> --prompt ...` (one prompt
  per name): all agents started, and each one wrote its file.
- `orch-go dispatch <agent> --rename <new> "<task>" --with <file>`: refills an idle agent with a
  new name. The monitor keeps following it.
- `orch-go monitor` through the Monitor tool with `timeout_ms: 1800000`: one `DONE` line per
  agent.
- The plugin sometimes sends a `DONE` line twice (once as a monitor event, once as a prompt).
  Read the report once. The second copy needs no action.

## Task template for a check

```markdown
## T<n> <title>
Sites: <the exact list, or the report file that holds it>
Question per site: <one yes/no question about the code at that site>
Example: <one site and its correct answer>
Answer per site: `done` with path:line, or `not done` with the one exact edit left.
A name the plan uses that does not exist: `not done`, with the edit that creates it. Do not ask.
Write <report path>: one table, columns <...>. End with the counts done / not done.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
```
