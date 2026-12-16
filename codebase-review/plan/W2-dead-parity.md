Read first: the findings in your task. Goal: the Go lint gate is green: dead code goes, and every error is acted on. Run Go commands from packages/orch-go.
Rules: "unused" and "unparam" mean dead code: delete the code, or the parameter or result that is always the same, and change each caller. Never `_` in place of the name, never a use added to keep the code. "errcheck": the caller acts on the error or returns it, wrapped with %w; never a blank discard.
A deletion can make more code unused: run the lint again on your packages until it is clean.
Do not edit these files: another session is changing them. A finding in one of them goes in your report as file:line and stays.
- packages/orch-go/internal/adapters/pi.go
- packages/orch-go/internal/adapters/pi_test.go
- packages/orch-go/internal/assets/help/models.md
- packages/orch-go/internal/assets/skills/orch/evals/plan-per-agent-harness/case.yaml
- packages/orch-go/internal/commands/verbs/export_test.go
- packages/orch-go/internal/commands/verbs/models.go
- packages/orch-go/internal/commands/verbs/models_test.go
- packages/orch-go/internal/commands/verbs/settings.go
- packages/orch-go/internal/commands/verbs/settings_test.go
- packages/orch-go/internal/daemon/server/handlers/lifecycle.go
- packages/orch-go/internal/daemon/server/launch/launch-policy.go
- packages/orch-go/internal/daemon/server/spawn/admission/models.go
- packages/orch-go/internal/daemon/server/spawn/placement.go
- packages/orch-go/internal/orchd/constants.gen.go
- packages/orch-go/internal/orchd/orchd.gen.go
- packages/orch-go/internal/orchd/schemas.gen.json
- packages/orch-go/internal/settings/fileschema/schema.gen.json
- packages/orch-go/internal/settings/help.go
- packages/orch-go/internal/settings/read.go
- packages/orch-go/internal/settings/registry.go
- packages/orch-go/internal/settings/write.go
- packages/orch-go/internal/settings/write_test.go
- packages/orch-go/internal/setup/composition/composition.go
- packages/orch-go/internal/setup/composition/composition_test.go
- packages/orch-go/internal/setup/composition/export_test.go
- packages/orch-go/internal/setup/wizard.go
- packages/orch-go/internal/types/adapter.go
- packages/orch-go/internal/types/command.go
- packages/orch-go/internal/types/policy.go
- packages/orch-go/internal/types/settings-file.gen.go
- packages/orch-go/internal/types/settings-values.gen.go

## E Dead code and errors in the remaining packages
Findings (golangci-lint, file:line:col: message):
- internal/tui/terminal_unix_test.go:20:18: Error return value of `file.Close` is not checked (errcheck)
- internal/worktrees/providers_test.go:26:15: fakeExec - reply always receives "" (unparam)
- internal/control/link-model_test.go:8:6: type linkModelEvents is unused (unused)
- internal/control/link-model_test.go:14:31: func linkModelEvents.OnApplied is unused (unused)
- internal/control/link-model_test.go:15:31: func linkModelEvents.OnOutcome is unused (unused)
- internal/control/link-model_test.go:19:31: func linkModelEvents.OnError is unused (unused)
- internal/extensions/claude/record_test.go:30:6: func recordFromJSON is unused (unused)
- internal/grants/garm/terminal/terminal_parity_test.go:7:6: type terminalParityExit is unused (unused)
- internal/grants/garm/terminal/terminal_parity_test.go:9:29: func terminalParityExit.Error is unused (unused)
- internal/grants/garm/terminal/terminal_parity_test.go:10:29: func terminalParityExit.ExitCode is unused (unused)
- internal/hosts/link/link_parity_test.go:8:6: type linkParityProcess is unused (unused)
- internal/hosts/link/link_parity_test.go:15:29: func (*linkParityProcess).Stdin is unused (unused)
- internal/hosts/link/link_parity_test.go:16:29: func (*linkParityProcess).Stdout is unused (unused)
- internal/hosts/link/link_parity_test.go:17:29: func (*linkParityProcess).Stderr is unused (unused)
- internal/hosts/link/link_parity_test.go:18:29: func (*linkParityProcess).Exited is unused (unused)
- internal/hosts/link/link_parity_test.go:19:29: func (*linkParityProcess).Kill is unused (unused)
- internal/identity/self/store_test.go:12:6: func openTestStore is unused (unused)
- internal/processplace/process-place_test.go:3:6: type fakeProcessProbe is unused (unused)
- internal/processplace/process-place_test.go:5:25: func fakeProcessProbe.IsAlive is unused (unused)
- internal/processplace/process-place_test.go:6:25: func fakeProcessProbe.StartToken is unused (unused)
- internal/worktrees/providers_test.go:19:6: type providerRun is unused (unused)
- internal/worktrees/providers_test.go:38:6: func envWith is unused (unused)
Lint: go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --enable-only unused,errcheck,unparam ./internal/control/ ./internal/extensions/claude/ ./internal/grants/garm/terminal/ ./internal/hosts/link/ ./internal/identity/self/ ./internal/processplace/ ./internal/tui/ ./internal/worktrees/
Verify: go build ./... && go vet ./internal/control/ ./internal/extensions/claude/ ./internal/grants/garm/terminal/ ./internal/hosts/link/ ./internal/identity/self/ ./internal/processplace/ ./internal/tui/ ./internal/worktrees/ && go test ./internal/control/ ./internal/extensions/claude/ ./internal/grants/garm/terminal/ ./internal/hosts/link/ ./internal/identity/self/ ./internal/processplace/ ./internal/tui/ ./internal/worktrees/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
