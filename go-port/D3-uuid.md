# D3: one random UUID

`packages/orch-go/internal/util/util.go` now has `func RandomUUID() string`, a random version 4 UUID (crypto/rand never fails, so there is no error), tested in `util_test.go`. Seven hand-written copies go, and every caller calls `util.RandomUUID()`.

Paths are under `packages/orch-go/`. Import `util` as `"github.com/BryanCE/orch/packages/orch-go/internal/util"` where a file does not have it yet. After the edits, delete every import a file no longer uses (`crypto/rand`, `encoding/hex`, `fmt`).

Verify (from the repo root): `gofmt -l <your files>` prints nothing. Do not run `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them.

## T1 every UUID through util.RandomUUID
Delete these functions and their doc comments:
- `internal/commands/verbs/host.go` `randomUUID` (L280).
- `internal/queue/queue.go` `newUUID` (L352).
- `internal/daemon/server/status-report.go` `newRunID` (L325).
- `internal/daemon/server/mail.go` `mailID` (L261).
- `internal/daemon/server/session-agents.go` `randomUUID` (L188).
- `internal/daemon/server/work-loop.go` `RandomUUID` (L32).
- `internal/daemon/server/handlers/lifecycle.go` `randomUUID` (L48).
Rewrite each call. A call that returned an error, `id, err := randomUUID()` followed by `if err != nil { ... }`, becomes `id := util.RandomUUID()` and its error check goes. Where the error variable is declared earlier and assigned (`dispatchID, err = RandomUUID()`), the line becomes `dispatchID = util.RandomUUID()` and its error check goes; keep `err`'s declaration only if something else still assigns it. The calls:
- `internal/commands/verbs/host.go` L299; `internal/queue/queue.go` L289.
- `internal/daemon/server/work-loop.go` L293, L750; `rpc.go` L340; `status-report.go` L343; `mail.go` L276; `session-agents.go` L285.
- `internal/daemon/server/handlers/write.go` L495, L771; `handlers/lifecycle.go` L309, L402.
- `internal/daemon/server/council/council.go` L404: `server.RandomUUID()` becomes `util.RandomUUID()`.
Delete these tests of the deleted copies, whole function each: `TestRandomUUID` in `internal/commands/verbs/host_test.go` (L179) and in `internal/daemon/server/handlers/write_test.go` (L43); `TestRandomUUIDIsAVersionFourUUID` in `internal/daemon/server/work-loop_test.go` (L118); `TestNewRunIDIsAVersionFourUUID` in `internal/daemon/server/status-report_test.go` (L160); `TestRandomUUIDIsVersion4` in `internal/daemon/server/session-agents_test.go` (L133) and in `internal/daemon/server/handlers/lifecycle_test.go` (L9).
Verify: every file above.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
