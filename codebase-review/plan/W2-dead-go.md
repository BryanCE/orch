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

## A Dead code and errors in daemon/server/handlers
Findings (golangci-lint, file:line:col: message):
- internal/daemon/server/handlers/peer_parity_test.go:12:6: type peerContext is unused (unused)
- internal/daemon/server/handlers/peer_parity_test.go:16:22: func peerContext.request is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:11:6: type parityScreenHolder is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:19:30: func (*parityScreenHolder).Start is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:22:30: func (*parityScreenHolder).Has is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:23:30: func (*parityScreenHolder).Snapshot is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:26:30: func (*parityScreenHolder).Text is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:27:30: func (*parityScreenHolder).Write is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:31:30: func (*parityScreenHolder).Resize is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:35:30: func (*parityScreenHolder).Kill is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:36:30: func (*parityScreenHolder).Count is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:37:30: func (*parityScreenHolder).Ids is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:38:30: func (*parityScreenHolder).KillAll is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:39:30: func (*parityScreenHolder).Subscribe is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:45:6: type parityScreenConnection is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:54:34: func (*parityScreenConnection).Open is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:57:34: func (*parityScreenConnection).Push is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:69:6: func chunkValue is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:80:32: func (*parityScreenConnection).Source is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:81:32: func (*parityScreenConnection).Attached is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:82:32: func (*parityScreenConnection).Close is unused (unused)
- internal/daemon/server/handlers/screen_parity_test.go:83:32: func (*parityScreenConnection).CloseAll is unused (unused)
Lint: go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --enable-only unused,errcheck,unparam ./internal/daemon/server/handlers/
Verify: go build ./... && go vet ./internal/daemon/server/handlers/ && go test ./internal/daemon/server/handlers/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## B Dead code and errors in daemon/server and its small packages
Findings (golangci-lint, file:line:col: message):
- internal/daemon/server/rpc_test.go:103:18: Error return value of `conn.Close` is not checked (errcheck)
- internal/daemon/client/scenario_test.go:20:6: func outcome is unused (unused)
- internal/daemon/client/serve_parity_test.go:7:6: type serveOutput is unused (unused)
- internal/daemon/client/serve_parity_test.go:12:23: func (*serveOutput).Write is unused (unused)
- internal/daemon/server/acp-driver_parity_test.go:11:6: type parityACPProcess is unused (unused)
- internal/daemon/server/acp-driver_parity_test.go:15:28: func (*parityACPProcess).Spawn is unused (unused)
- internal/daemon/server/launch/setup_test.go:21:6: type stubShim is unused (unused)
- internal/daemon/server/launch/setup_test.go:23:17: func stubShim.InstallShim is unused (unused)
- internal/daemon/server/launch/setup_test.go:27:17: func stubShim.DiagnoseShim is unused (unused)
- internal/daemon/server/screens_test.go:3:6: type testScreenOutput is unused (unused)
- internal/daemon/server/screens_test.go:9:28: func (*testScreenOutput).Write is unused (unused)
- internal/daemon/server/screens_test.go:15:28: func (*testScreenOutput).Destroyed is unused (unused)
- internal/daemon/server/screens_test.go:16:28: func (*testScreenOutput).WritableEnded is unused (unused)
- internal/daemon/server/screens_test.go:17:28: func (*testScreenOutput).OnDrain is unused (unused)
- internal/daemon/server/screens_test.go:19:6: type testScreenSource is unused (unused)
- internal/daemon/server/screens_test.go:24:26: func (*testScreenSource).Input is unused (unused)
- internal/daemon/server/screens_test.go:25:26: func (*testScreenSource).Resize is unused (unused)
- internal/daemon/server/screens_test.go:26:28: func (*testScreenSource).Refresh is unused (unused)
- internal/daemon/server/screens_test.go:27:28: func (*testScreenSource).Release is unused (unused)
- internal/daemon/server/spawn/admission/models_parity_test.go:9:6: type parityModelCatalogue is unused (unused)
- internal/daemon/server/spawn/admission/models_parity_test.go:11:29: func parityModelCatalogue.Read is unused (unused)
- internal/daemon/server/spawn/admission/models_parity_test.go:18:29: func parityModelCatalogue.Warm is unused (unused)
- internal/daemon/server/spawn/admission/models_parity_test.go:21:29: func parityModelCatalogue.Forget is unused (unused)
- internal/daemon/server/state_parity_test.go:3:6: func normalizeStatePidValue is unused (unused)
- internal/daemon/server/status-report_parity_test.go:3:6: func normalizeStatusReportDispatch is unused (unused)
- internal/daemon/server/tabs/tabs_parity_test.go:10:6: type parityTabHome is unused (unused)
- internal/daemon/server/tabs/tabs_parity_test.go:15:24: func parityTabHome.List is unused (unused)
- internal/daemon/server/tabs/tabs_parity_test.go:19:6: type parityTabBackend is unused (unused)
- internal/daemon/server/tabs/tabs_parity_test.go:23:25: func parityTabBackend.ID is unused (unused)
- internal/daemon/server/terminal-relaunch_parity_test.go:10:6: type keysTaken is unused (unused)
- internal/daemon/server/terminal-relaunch_parity_test.go:12:19: func (*keysTaken).Shell is unused (unused)
- internal/daemon/server/terminal-relaunch_parity_test.go:13:19: func (*keysTaken).Submit is unused (unused)
- internal/daemon/server/terminal-relaunch_parity_test.go:16:21: func (*keysTaken).SendKeys is unused (unused)
- internal/daemon/server/terminal-relaunch_parity_test.go:20:19: func (*keysTaken).Focus is unused (unused)
Lint: go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --enable-only unused,errcheck,unparam ./internal/daemon/client/ ./internal/daemon/server/ ./internal/daemon/server/launch/ ./internal/daemon/server/spawn/admission/ ./internal/daemon/server/tabs/
Verify: go build ./... && go vet ./internal/daemon/client/ ./internal/daemon/server/ ./internal/daemon/server/launch/ ./internal/daemon/server/spawn/admission/ ./internal/daemon/server/tabs/ && go test ./internal/daemon/client/ ./internal/daemon/server/ ./internal/daemon/server/launch/ ./internal/daemon/server/spawn/admission/ ./internal/daemon/server/tabs/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
