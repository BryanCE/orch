Make one Go package of packages/orch-go compile. This is the checkpoint: compile checks are allowed now.

The check: `/tmp/claude-1000/s/418599984940/scratchpad/tc <package dir>` prints every compile error in that package's files, tests included, then one count line, `tc: <n> errors in <dir>`. It changes nothing. Run it, fix, run it again, until the count line reads 0 or only the errors the rules below leave. The count line is the only proof: output with no count line, or a line that starts `tc: FAILED`, means the check did not run, and you report that line as it is.

Rules:
- Edit only files in your package's directory.
- Fix the code so it does what its TypeScript source does. `go-port/layout.tsv` maps each Go file back to its source under packages/orch/src. Never delete code or a test to get past an error.
- A name from another package that exists under another spelling or signature: read that package's Go file and change your call to the real one.
- A name another package should have and lacks: do not write it there. Append one line to go-port/findings/missing.txt with `echo`: `<its package dir> | <Name and the signature you need> | <the TypeScript file it ports>`. Leave your call as it is.
- Two declarations of one name in your package: keep the one in the file the layout names for its TypeScript source, delete the other, and make every caller use the kept one.
- `wire.<Method>Params`, `wire.<Method>Result`, `types.SettingsFile` and `fileschema.SchemaJSON` are generated later: leave errors that name only those.
- In package internal/commands the shared helpers are these, and every other copy goes: `CallDaemon`, `WriteRpc`, `AskDaemon`, `ReadRpc` and `JSONText` in daemon.go, `WhoAmI`, `DaemonClientOf` and `LogFields` in self.go, `ParseCommand` in registry.go, `ResolveEntity` in resolve.go.
- Run `gofmt -w` on the files you edit. Run no test.
- Never ask a question.
Report: one line, with the last count line the check printed, word for word. "clean: <count line>" or "left: <count line>; <missing names or generated names>".

