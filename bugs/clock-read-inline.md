# The clock is read inline in 24 places, two ways

Logic reads `time.Now()` itself in milliseconds, as `float64(time.Now().UnixMilli())` or as `float64(time.Now().UnixNano()) / float64(time.Millisecond)`. The injection skill says a clock is injected as a function, built once at the root. Build one `now func() float64` at the root and inject it; delete the inline reads. Places:

- `internal/backends/held/index.go:363`
- `internal/commands/grant.go:119`
- `internal/commands/lock.go:215`
- `internal/commands/logs.go:108`
- `internal/commands/lifecycle/index.go:53`
- `internal/commands/verbs/host.go:153`
- `internal/daemon/server/guard.go:18`
- `internal/daemon/server/replay.go:52`
- `internal/daemon/server/session-agents.go:258`
- `internal/daemon/server/session-registry.go:210`
- `internal/daemon/server/handlers/drive.go:35`
- `internal/daemon/server/handlers/fleet.go:27`
- `internal/daemon/server/handlers/grant-linked.go:133`
- `internal/daemon/server/handlers/tool-gate.go:95`
- `internal/daemon/server/orchd/orchd.go:87`
- `internal/daemon/server/spawn/index/index.go:83`
- `internal/extensions/claude/hooks.go:405`
- `internal/extensions/claude/hooks.go:421`
- `internal/extensions/claude/hooks.go:462`
- `internal/format/format.go:69`
- `internal/log/log.go:130`
- `internal/store/outbox-rows.go:39`
