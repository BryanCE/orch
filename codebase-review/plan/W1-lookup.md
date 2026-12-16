Read first: codebase-review/REVIEW.md sections "G3" and "P3.2". Goal: a site map for P3.2, machine facts at the root. Read only: edit no source file. Each task writes one report file and nothing else. Leave out `_test.go`, `.test.ts`, generated files (`*_gen.go`, `internal/apigen`, `routes.gen.*`) and `packages/orch-go/tools`.
Each report row: `file:line | enclosing function | the fact read | what the function already receives that reaches the root (types.Services, a ctx, a struct field, nothing) | the nearest caller up the chain that holds types.Services or is a cmd/ main, as file:line`.

## L1 Go environment, host and process sites
Question: every call in packages/orch-go/internal and packages/orch-go/cmd of `os.Getenv`, `os.LookupEnv`, `os.Environ`, `os.Hostname`, `exec.Command`, `exec.CommandContext`, and `run.Exec`.
Write codebase-review/p32/go-env-exec.md: one table per package, rows as above. End with one line per package: how many sites, and whether one parameter at the package's entry would reach all of them.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: codebase-review/p32/go-env-exec.md, <n> sites" or "blocked: <exact error>".

## L2 Go clock and context sites
Question: every call in packages/orch-go/internal of `time.Now`, `time.Sleep`, `time.Since`, `time.After`, `time.NewTimer`, `time.NewTicker`, `context.Background`, `context.TODO`, and every struct field of type `context.Context`.
Write codebase-review/p32/go-clock-context.md: one table per package, rows as above. For a `context.Background`, add whether a caller's ctx is in scope at that line. End with one line per package as in the other reports.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: codebase-review/p32/go-clock-context.md, <n> sites" or "blocked: <exact error>".

## L3 Go command output and exit code
Question: every use of `commands.Stdout`, `Stdout` inside package commands, `commands.ExitCode`, `ExitCode` inside package commands, `os.Stdout`, `os.Stderr` in packages/orch-go/internal and packages/orch-go/cmd.
Write codebase-review/p32/go-stdout-exit.md. Group by function, not by line: one row per function that touches them, with its line count of uses, its signature, and the chain from `index.CommandLine.Run` (internal/commands/index/index.go:391) down to it as function names. Then a list of every `_test.go` line that assigns `commands.Stdout` or `commands.ExitCode`. End with the count of distinct functions and of distinct signatures that would gain a writer parameter.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: codebase-review/p32/go-stdout-exit.md, <n> functions" or "blocked: <exact error>".

## L4 TypeScript machine facts
Question: every use of `Date.now`, `new Date()` with no argument, `process.env`, `process.stdout`, `process.exitCode`, `process.exit`, `os.hostname`, `execFileSync`, `spawnSync`, `Bun.spawn` in packages/orch/src.
Write codebase-review/p32/ts-facts.md: rows as above, with "types.Services" read as the TypeScript `Services` type of packages/orch/src (find its declaration and name its file:line at the top). Mark the sites in the entry files `bin/orch.ts` and `src/daemon/server/orchd.ts` (or wherever the orchd entry is) as roots. End with one line per directory: how many sites.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: codebase-review/p32/ts-facts.md, <n> sites" or "blocked: <exact error>".
