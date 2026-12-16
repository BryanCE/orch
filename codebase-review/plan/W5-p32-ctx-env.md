Read first: codebase-review/REVIEW.md section "G3" (context.Background below main). Goal: P3.2 slice 3: no code under internal/ starts from context.Background() or context.TODO(); each call runs on the context of the request or the process that asked for it. Run Go commands from packages/orch-go.

The contract, the same in every task:
1. A function that calls `context.Background()` or `context.TODO()` and has a `ctx` in scope uses that `ctx`.
2. A function with no ctx gains `ctx context.Context` as its first parameter. Each caller passes its own ctx; a caller with no ctx gains one the same way, until a function that has one. A caller in a file of another task: edit only that call line, adding `ctx`.
3. Work inside orchd that lives as long as the daemon, not as long as one request, runs on the daemon's context, `state.Work`. A callback or goroutine that must finish after its request ends uses `context.WithoutCancel(ctx)`, with a one-line comment that says why.
4. context.Background() stays only in a cmd/ main and in a _test.go file.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task (internal/commands is one now) is `pending`.

## C1 context.Background in internal/agent
Apply the contract to every context.Background() and context.TODO() in packages/orch-go/internal/agent/tools.go, packages/orch-go/internal/agent/presence.go, packages/orch-go/internal/agent/peer-tools.go, packages/orch-go/internal/agent/daemon-client.go, and to their tests where a signature changes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## C2 context.Background in orchd
Apply the contract to every context.Background() and context.TODO() in packages/orch-go/internal/daemon/server/session-agents.go, packages/orch-go/internal/daemon/server/spawn/plan.go, packages/orch-go/internal/daemon/server/spawn/placement.go, packages/orch-go/internal/daemon/server/orchd/orchd.go, packages/orch-go/internal/daemon/server/held-ending.go, packages/orch-go/internal/daemon/server/handlers/write.go, packages/orch-go/internal/daemon/server/handlers/host.go, packages/orch-go/internal/daemon/server/events.go, packages/orch-go/internal/daemon/server/doctor/notify.go, packages/orch-go/internal/daemon/server/servertest/servertest.go, and to their tests where a signature changes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## C3 context.Background in settings, setup and presence
Apply the contract to every context.Background() and context.TODO() in packages/orch-go/internal/settings/registry.go, packages/orch-go/internal/settings/auto-repair.go, packages/orch-go/internal/setup/io.go, packages/orch-go/internal/presence/store.go, and to their tests where a signature changes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
