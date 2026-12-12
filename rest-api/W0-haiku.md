Read first: packages/orch/src/protocol/methods.ts (RPC_PARAMS, RPC_RESULTS), packages/orch/src/daemon/server/handlers/table.ts, packages/orch/src/daemon/server/rpc.ts. Goal: orchd's HTTP API becomes resource-oriented REST. This lookup records what each RPC method is, so the lead can give it a REST path and verb. Read only. Edit no source file.

For every method named in your section, find its params and result schema in methods.ts, its server handler (handlers/table.ts maps method to handler; rpc.ts answers watch, await-pushes, register-session, claim-identity, peer-hello itself), and every caller (grep the quoted method name in packages/orch/src, packages/orch/extensions, packages/web/src).
Write one table row per method:
`method | does (one plain line) | reads or changes state | resource noun (agent, task, question, space, host, grant, council, setting, run, review, daemon, screen, tab, orch, session) | the params that name the resource (e.g. target, name, id) | other params | result (the schema name or its top-level keys) | streams (yes/no, from RPC_STREAMS in src/protocol/lines.ts) | callers (file:line, up to 3) | who calls it (cli, harness extension, peer orchd, web, orchd itself)`

## L1 Methods: abort ack admit-model adopt adopt-agent agent-closed agent-pane agent-read agent-status agent-wait agent-worktree answer attach attach-screen await-answer await-pushes capacity catalogue-refresh claim-identity clean clear-session close-targets command-lock command-unlock control-outcome council-close council-convene council-round council-scores council-steer daemon-status detach dispatch
The methods: abort ack admit-model adopt adopt-agent agent-closed agent-pane agent-read agent-status agent-wait agent-worktree answer attach attach-screen await-answer await-pushes capacity catalogue-refresh claim-identity clean clear-session close-targets command-lock command-unlock control-outcome council-close council-convene council-round council-scores council-steer daemon-status detach dispatch.
Write the table to /home/bryan/orch/rest-api/findings/methods-1.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/methods-1.md" or "blocked: <exact error>".

## L2 Methods: doctor drop-question end-streams enqueue environment-labels fleet grant grant-challenge grant-signed grant-signer grant-signer-set grant-test grants harness-catalogues harness-files-sync host-authorize host-check host-forget host-key host-scan host-trust hosts lifecycle mail-text message notifier-probe notify notify-test orch-pair orch-unpair orchs orphans owned-agents peer-alive
The methods: doctor drop-question end-streams enqueue environment-labels fleet grant grant-challenge grant-signed grant-signer grant-signer-set grant-test grants harness-catalogues harness-files-sync host-authorize host-check host-forget host-key host-scan host-trust hosts lifecycle mail-text message notifier-probe notify notify-test orch-pair orch-unpair orchs orphans owned-agents peer-alive.
Write the table to /home/bryan/orch/rest-api/findings/methods-2.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/methods-2.md" or "blocked: <exact error>".

## L3 Methods: peer-attach-screen peer-drive peer-grant peer-grants peer-hello peer-questions peer-read peer-status peer-view peer-worktree plexers-available process-live prompt-entries question questions queue-cancel queue-edit queue-intake queue-list queue-reap queue-take-on reap reap-candidates reclaim register-session reload rename report-harness-event report-prompt report-result report-status
The methods: peer-attach-screen peer-drive peer-grant peer-grants peer-hello peer-questions peer-read peer-status peer-view peer-worktree plexers-available process-live prompt-entries question questions queue-cancel queue-edit queue-intake queue-list queue-reap queue-take-on reap reap-candidates reclaim register-session reload rename report-harness-event report-prompt report-result report-status.
Write the table to /home/bryan/orch/rest-api/findings/methods-3.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/methods-3.md" or "blocked: <exact error>".

## L4 Methods: resolve-lifecycle resolve-target reviews run runs screen-detach screen-input screen-resize self set-handle set-model settings-read settings-reload settings-write setup-install setup-integrate setup-prerequisites skills-install space-create space-delete space-focus space-rename spaces spawn spawn-headless status steer subscribe-events tab tile tool-gate update update-check watch
The methods: resolve-lifecycle resolve-target reviews run runs screen-detach screen-input screen-resize self set-handle set-model settings-read settings-reload settings-write setup-install setup-integrate setup-prerequisites skills-install space-create space-delete space-focus space-rename spaces spawn spawn-headless status steer subscribe-events tab tile tool-gate update update-check watch.
Write the table to /home/bryan/orch/rest-api/findings/methods-4.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/methods-4.md" or "blocked: <exact error>".
