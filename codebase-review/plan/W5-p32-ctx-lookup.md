Read first: codebase-review/REVIEW.md section "G3" (context.Background below main). Goal: P3.2 slice 3: no code under internal/ starts from context.Background() or context.TODO(); each call runs on the context of the request or the process that asked for it. Run Go commands from packages/orch-go.

The contract, the same in every task:
1. A function that calls `context.Background()` or `context.TODO()` and has a `ctx` in scope uses that `ctx`.
2. A function with no ctx gains `ctx context.Context` as its first parameter. Each caller passes its own ctx; a caller with no ctx gains one the same way, until a function that has one. A caller in a file of another task: edit only that call line, adding `ctx`.
3. Work inside orchd that lives as long as the daemon, not as long as one request, runs on the daemon's context, `state.Work`. A callback or goroutine that must finish after its request ends uses `context.WithoutCancel(ctx)`, with a one-line comment that says why.
4. context.Background() stays only in a cmd/ main and in a _test.go file.
Verify: `gofmt -l` on your files, then `go vet` and `go test` on your packages. A failure only in a package of another task (internal/commands is one now) is `pending`.

## C4 context.Background in the store, worktrees and util
Apply the contract to every context.Background() and context.TODO() in packages/orch-go/internal/store/write-queue.go, packages/orch-go/internal/store/storetest/handle.go, packages/orch-go/internal/store/open.go, packages/orch-go/internal/store/inspect.go, packages/orch-go/internal/store/connection.go, packages/orch-go/internal/worktrees/repository.go, packages/orch-go/internal/util/start-token_unix.go, and to their tests where a signature changes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## C5 context.Background in adapters and backends
Apply the contract to every context.Background() and context.TODO() in packages/orch-go/internal/adapters/opencode-session.go, packages/orch-go/internal/adapters/opencode-server.go, packages/orch-go/internal/adapters/claude.go, packages/orch-go/internal/adapters/claude-version.go, packages/orch-go/internal/backends/process.go, packages/orch-go/internal/backends/orca/index.go, packages/orch-go/internal/backends/herdr/hud.go, and to their tests where a signature changes.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
