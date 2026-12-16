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

## C Dead code and errors in settings, setup, services
Findings (golangci-lint, file:line:col: message):
- internal/services/services_parity_test.go:9:6: type parityCatalogue is unused (unused)
- internal/services/services_parity_test.go:11:24: func parityCatalogue.Read is unused (unused)
- internal/services/services_parity_test.go:18:24: func parityCatalogue.Warm is unused (unused)
- internal/services/services_parity_test.go:21:24: func parityCatalogue.Forget is unused (unused)
- internal/settings/display_test.go:12:6: type displayManager is unused (unused)
- internal/settings/display_test.go:14:25: func displayManager.File is unused (unused)
- internal/settings/display_test.go:15:25: func displayManager.Scope is unused (unused)
- internal/settings/display_test.go:16:23: func displayManager.Current is unused (unused)
- internal/settings/display_test.go:17:23: func displayManager.CurrentOrNull is unused (unused)
- internal/settings/display_test.go:18:23: func displayManager.Effective is unused (unused)
- internal/settings/display_test.go:19:23: func displayManager.Text is unused (unused)
- internal/settings/display_test.go:20:23: func displayManager.Timeouts is unused (unused)
- internal/settings/display_test.go:23:23: func displayManager.Reload is unused (unused)
- internal/settings/display_test.go:24:23: func displayManager.Update is unused (unused)
- internal/settings/handler_test.go:17:7: const changeWait is unused (unused)
- internal/settings/handler_test.go:65:23: func handlerScene.nextChange is unused (unused)
- internal/settings/shell/driven_test.go:17:7: const settingsFile is unused (unused)
- internal/settings/shell/driven_test.go:20:6: func scriptKey is unused (unused)
- internal/settings/shell/driven_test.go:31:6: func layersOver is unused (unused)
- internal/settings/shell/driven_test.go:44:6: func driven is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:9:6: type wizardParityPrompter is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:13:32: func (*wizardParityPrompter).PromptText is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:16:32: func (*wizardParityPrompter).PromptSelect is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:19:32: func (*wizardParityPrompter).PromptAutocomplete is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:22:32: func (*wizardParityPrompter).PromptMultiselect is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:26:32: func (*wizardParityPrompter).PromptAutocompleteMultiselect is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:29:32: func (*wizardParityPrompter).LogStep is unused (unused)
- internal/setup/doctor-wizard_parity_test.go:30:32: func (*wizardParityPrompter).LogWarning is unused (unused)
Lint: go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --enable-only unused,errcheck,unparam ./internal/services/ ./internal/settings/ ./internal/settings/shell/ ./internal/setup/
Verify: go build ./... && go vet ./internal/services/ ./internal/settings/ ./internal/settings/shell/ ./internal/setup/ && go test ./internal/services/ ./internal/settings/ ./internal/settings/shell/ ./internal/setup/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D Dead code and errors in commands/spawn, backends, store
Findings (golangci-lint, file:line:col: message):
- internal/backends/backend_test.go:12:6: type launchHarness is unused (unused)
- internal/backends/backend_test.go:17:24: func launchHarness.InteractiveArgv is unused (unused)
- internal/backends/backend_test.go:19:6: type launchWorker is unused (unused)
- internal/backends/backend_test.go:24:23: func launchWorker.RestrictedInteractiveArgv is unused (unused)
- internal/backends/herdr/wire_test.go:10:6: type parseResult is unused (unused)
- internal/backends/herdr/wire_test.go:15:6: func parsed is unused (unused)
- internal/backends/orca/index_parity_test.go:8:6: type orcaParityResult is unused (unused)
- internal/backends/orca/index_parity_test.go:13:6: type orcaParityError is unused (unused)
- internal/backends/orca/index_parity_test.go:17:6: func result is unused (unused)
- internal/backends/shell-ready_test.go:9:6: type foregroundRole is unused (unused)
- internal/backends/shell-ready_test.go:11:25: func foregroundRole.Read is unused (unused)
- internal/backends/shell-ready_test.go:15:6: type foregroundBackend is unused (unused)
- internal/backends/shell-ready_test.go:19:28: func foregroundBackend.Foreground is unused (unused)
- internal/backends/tiling_test.go:9:6: type layoutRole is unused (unused)
- internal/backends/tiling_test.go:13:21: func layoutRole.Read is unused (unused)
- internal/commands/spawn/up_parity_test.go:10:6: type upParitySettings is unused (unused)
- internal/commands/spawn/up_parity_test.go:12:27: func upParitySettings.File is unused (unused)
- internal/commands/spawn/up_parity_test.go:13:27: func upParitySettings.Scope is unused (unused)
- internal/commands/spawn/up_parity_test.go:14:27: func upParitySettings.Current is unused (unused)
- internal/commands/spawn/up_parity_test.go:15:27: func upParitySettings.CurrentOrNull is unused (unused)
- internal/commands/spawn/up_parity_test.go:16:27: func upParitySettings.Effective is unused (unused)
- internal/commands/spawn/up_parity_test.go:17:27: func upParitySettings.Text is unused (unused)
- internal/commands/spawn/up_parity_test.go:20:27: func upParitySettings.Timeouts is unused (unused)
- internal/commands/spawn/up_parity_test.go:23:27: func upParitySettings.Reload is unused (unused)
- internal/commands/spawn/up_parity_test.go:24:27: func upParitySettings.Update is unused (unused)
- internal/store/connection_test.go:85:6: func schemaRows is unused (unused)
- internal/store/connection_test.go:98:6: func assertSnapshots is unused (unused)
- internal/store/connection_test.go:111:6: func assertMigrationRecord is unused (unused)
- internal/store/connection_test.go:122:6: func checkMigrationAppliedAt is unused (unused)
- internal/store/connection_test.go:130:6: func mustJSON is unused (unused)
- internal/store/seed-parity-agents_test.go:14:6: func seedParityAgents is unused (unused)
Lint: go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --enable-only unused,errcheck,unparam ./internal/backends/ ./internal/backends/herdr/ ./internal/backends/orca/ ./internal/commands/spawn/ ./internal/store/
Verify: go build ./... && go vet ./internal/backends/ ./internal/backends/herdr/ ./internal/backends/orca/ ./internal/commands/spawn/ ./internal/store/ && go test ./internal/backends/ ./internal/backends/herdr/ ./internal/backends/orca/ ./internal/commands/spawn/ ./internal/store/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
