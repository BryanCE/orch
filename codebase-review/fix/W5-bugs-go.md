# W5 fix: Go bugs from codebase-review/BUGS.md

Each bug has a section in `codebase-review/BUGS.md` with `Where` (file and line), `Effect` and `Fix`.
The `Fix` line is the end state. For each bug:
1. Read the bug's section and the code at `Where`.
2. Make the edit that `Fix` names, in idiomatic Go: an error is a returned `error`, a closed set of
   kinds is a defined type with an exhaustive `switch`, and an unknown value from the wire is an error.
3. Add one test in the package's `_test.go` file that fails on the old code and passes on the new
   code. The test crosses the exported function or the handler, not a private helper.
4. Change each caller that the new signature breaks.
Other agents edit the machine-facts code (`os.Getenv`, clock and process start parameters) in this
module at the same time. Do not revert a line you did not write. If `go build ./...` fails only in a
file you did not edit, that is `pending`.
Go runs on Windows. Verify, with your packages in place of `<pkgs>`:
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch-go; gofmt -l <your files>; go build ./...; go vet <pkgs>; go test <pkgs>"`

## BG1 Bugs B17, B18, B24, B29
Fix B17 (`internal/daemon/server/fleet-rows.go:225`), B18 (`internal/commands/status/table.go:125-135`),
B24 (`internal/daemon/server/host-events.go:420-425`) and B29 (`internal/council/stop.go:12-49, 100-123`).
Verify packages: `./internal/daemon/server/ ./internal/commands/status/ ./internal/council/`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## BG2 Bugs B16, B23, B25, B26
Fix B16 and B23 (`internal/daemon/server/handlers/write.go`), B25
(`internal/daemon/server/handlers/screen.go:233-237`) and B26 (`internal/commands/verbs/events.go:608, 625-626, 89-127`).
Verify packages: `./internal/daemon/server/handlers/ ./internal/commands/verbs/`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## BG3 Bugs B15 (Go part), B19, B22, B28
Fix the Go part of B15 (`internal/daemon/server/doctor/notify.go:24-27`), B19
(`internal/daemon/server/spawn/index/index.go:823-827`), B22
(`internal/daemon/server/acp-driver.go:159-164` and `acp-driver_test.go:149`) and B28
(`internal/agent/presence.go:561-601`).
Verify packages: `./internal/daemon/server/... ./internal/agent/`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## BG4 Bugs B30, B3, B13 (Go part), B14 (Go part)
Fix B30 (`internal/retry/retry.go`), B3 (`internal/settings/display.go:36-41,57-58`), the Go part of B13
(`internal/identity/self/self.go:77-79`) and the Go part of B14
(`internal/daemon/server/doctor/unrunnable-tasks.go:80-86`).
Verify packages: `./internal/retry/ ./internal/settings/ ./internal/identity/... ./internal/daemon/server/doctor/`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
