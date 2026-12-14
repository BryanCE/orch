# L4: settings read once and held

## Daemon settings holders

- `packages/orch/src/daemon/server/orchd.ts:194` — `daemon.tcp_port` is copied into `tcpPort` and passed to the RPC server. No subscriber restarts or updates the listener; a global settings change does not update this holder.
- `packages/orch-go/internal/daemon/server/orchd/orchd.go:438` — `daemon.tcp_port` is copied into `tcpPort` and passed as the listener port. No subscriber restarts or updates the listener.
- `packages/orch/src/daemon/server/orchd.ts:282-283` and `packages/orch/src/daemon/server/status-report.ts:274` — `daemon.liveness_poll_ms` is captured as the liveness interval used by `setInterval`. No subscriber recreates the tick.
- `packages/orch-go/internal/daemon/server/orchd/orchd.go:611` and `packages/orch-go/internal/daemon/server/status-report.go:649` — `daemon.liveness_poll_ms` is passed to `StartLivenessTick`, whose ticker is created from that interval. No subscriber stops and recreates the tick.
- `packages/orch/src/daemon/server/orchd.ts:288` — `daemon.work_tick_ms` is captured as `WorkOptions.tickMs`, used for each subsequent wait. No subscriber restarts the work loop or updates its wait interval.
- `packages/orch-go/internal/daemon/server/orchd/orchd.go:627` — `daemon.work_tick_ms` is captured as `WorkOptions.TickMs`, used for subsequent waits. No subscriber restarts the work loop or updates its wait interval.
- `packages/orch/src/daemon/server/orchd.ts:193, 235-236` — the logger's level is initialized from `logging.level` and held by the logger. The global-settings subscriber at `orchd.ts:235-236` calls `setLevel` again, so it is refreshed on global settings changes.
- `packages/orch-go/internal/daemon/server/orchd/orchd.go:433, 517-526` — the logger's level is initialized from `logging.level` and held by the logger. The global-settings subscriber at `orchd.go:517-526` calls `SetLevel` again, so it is refreshed on global settings changes.
- `packages/orch/src/daemon/server/orchd.ts:240-245` — `modelChoices` is a cached derivation of global model settings. The global-settings subscriber at `orchd.ts:241-249` recomputes it and refreshes adapter catalogues when it changes.
- `packages/orch-go/internal/daemon/server/orchd/orchd.go:534-560` — `modelChoices` is a cached derivation of global model settings. The global-settings subscriber at `orchd.go:542-560` recomputes it and refreshes adapter catalogues when it changes.
- `packages/orch/src/daemon/server/capacity.ts:9,16-21` — the capacity cache holds the `settings` object and its derived capacity. The subscriber at `packages/orch/src/daemon/server/orchd.ts:231` forgets it for every settings change; agent refreshes also invalidate it at `capacity.ts:13`.
- `packages/orch-go/internal/daemon/server/capacity.go:16-23, 74` — the capacity cache holds the settings pointer and derived capacity. The subscriber at `packages/orch-go/internal/daemon/server/orchd/orchd.go:505` forgets it for every settings change; agent refreshes also invalidate it at `capacity.go:31`.
- `packages/orch/src/daemon/server/session-agents.ts:165-166, 187, 224` — a global settings snapshot is put in `SessionOpenContext` and retained by the open session; PTY dimensions and the session-close timeout are read from it. No settings subscriber refreshes an open session's context.
- `packages/orch-go/internal/daemon/server/session-agents.go:146-151, 380, 459` — a global settings snapshot is put in `SessionOpenContext` and retained by the open session; the session-close timeout is read from it. No settings subscriber refreshes an open session's context.

The long-lived callbacks for held PTYs, receipt TTL, host links, slow-tool logging, subscriber queue size, monitor settings, and liveness row retention call the current settings accessor when used; they do not retain the setting value.

## Project settings holders

- `packages/orch/src/settings/handler.ts:11-12, 21-22, 44-75` — `projects` holds each project's merged settings and file watcher. On file change, the watcher replaces `entry.value` and emits a project change at `handler.ts:61-62`; on deletion it drops the entry and emits at `handler.ts:68`. A global change drops all project entries at `handler.ts:97-100`, so their next lookup uses the new global settings.
- `packages/orch-go/internal/settings/handler.go:13-14, 27-28, 75-153` — `projects` holds each project's merged settings and watcher. On file change, the watcher replaces `entry.value` and emits a project change at `handler.go:118-120`; on deletion it drops the entry and emits at `handler.go:130`. A global change drops all project entries at `handler.go:198-199`, so their next lookup uses the new global settings.
- The derived capacity caches above are the other project-settings-dependent holders refreshed on a project-file change: the all-settings-change subscriber forgets capacity. No other long-lived project-settings snapshots or derived holders were found in either daemon server.

## Holders nothing updates

- `daemon.tcp_port`: TypeScript and Go RPC listener port.
- `daemon.liveness_poll_ms`: TypeScript and Go liveness ticker interval.
- `daemon.work_tick_ms`: TypeScript and Go work-loop wait interval.
- Global settings snapshots in already-open TypeScript and Go agent sessions.
