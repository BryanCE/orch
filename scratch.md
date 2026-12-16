The change with the highest impact is P3.2, "Machine facts at the root" (review findings G3 and T4). Both builds get this change. Do P2.1, "CLI parity", first, because P3.2 changes the output path of every command.

Why P3.2

It fixes the root cause of other findings. Each build reads the environment, the clock, processes and stdout from inside its logic, and does not get them from the root. I counted the sites again just now, and the review counts are correct:

┌─────────────────────────────────────────────┬───────────────────────────┬───────────────────────────┐
│                Ambient read                 │       Go internal/        │          TS src/          │
├─────────────────────────────────────────────┼───────────────────────────┼───────────────────────────┤
│ commands.Stdout / Stdout. (a global writer) │ 313 uses, 20 test patches │ n/a                       │
├─────────────────────────────────────────────┼───────────────────────────┼───────────────────────────┤
│ os.Getenv / Environ / Hostname              │ 27                        │ 51 process.env            │
├─────────────────────────────────────────────┼───────────────────────────┼───────────────────────────┤
│ time.Now()                                  │ 19                        │ 120 Date.now()            │
├─────────────────────────────────────────────┼───────────────────────────┼───────────────────────────┤
│ context.Background() below main             │ 66                        │ n/a                       │
├─────────────────────────────────────────────┼───────────────────────────┼───────────────────────────┤
│ exec.Command                                │ 17                        │ (in util.ts, dispatch.ts) │
└─────────────────────────────────────────────┴───────────────────────────┴───────────────────────────┘

internal/commands/daemon.go:27-30 holds var Stdout = output.New(os.Stdout) and var ExitCode int. The comments say that these copy process.stdout and process.exitCode. This is the TypeScript shape, not Go.

A fix here also fixes other phases:
- G7 (tests). The 20 global patches go, and so do the tests that use time.Sleep and patch Date.now, process.env and fetch (P6.2, P6.3). Tests get fakes through constructors.
- G5 (callback bags). NewDaemonOwner fills 16 of its 17 fields from globals. presenceOptions and DoctorContext fill their fields from defaults in the same way. When the root supplies the dependencies, these become constructors with required parameters (P4.9).
- G1 (lifetimes). Each of the 66 context.Background() sites becomes the context of its caller. Then the P3.3 lifecycle owner can cancel the work.
- G8 (guards). The seams guard now makes commands.Stdout the required path, so the guard locks the bad pattern in place. The rewritten guard refuses the bad pattern.

The other candidates have less effect:
- G2 (swallowed errors) is local work at each site.
- G5 (dissolve types, the ID rename) is the largest job, but it changes names and places, not behaviour.
- G6 (split rpc.go) affects one area only.

The design, in short

cmd/orch, cmd/orchd, bin/orch.ts and orchd.ts each build one typed set of machine facts: env lookup, clock, output writer, command runner and host identity. Each consumer gets only the narrow function that it calls. Run takes a writer and returns an exit code. The commands.Stdout and commands.ExitCode globals are deleted. A guard refuses os.Getenv, time.Now, os.Stdout, exec.Command and context.Background outside cmd/ and the named shell files. A TypeScript guard does the same for Date.now and process.env.

Why P2.1 comes first

At the moment, no check compares Go with TypeScript (finding S1). P3.2 changes every write that a command makes. The CLI parity check does this:
1. It seeds one ORCH_DIR.
2. It runs each read-only command and each --json form with orch and with orch-go.
3. It compares the two outputs.

This check is small. It finds output drift that P3.2 causes. It is also the gate for all the work in Phase 4.

Should I start P2.1 (the CLI parity check) now, and then do P3.2 (machine facts at the root) in both builds?