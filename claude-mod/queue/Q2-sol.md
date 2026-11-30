Job: orch's Claude integration moved from hooks to a Claude Code mod that talks to orchd by HTTP over the daemon
socket. Nobody ran this code against a real Claude yet, so a careful read is the only proof.
This task is a review: change no file but your report under `claude-mod/findings/`. Run no `orch` verb, no build, no
test, no git command that changes state (`git diff` and `git show` are fine). All paths are inside `packages/orch/`.

## T1 Review: the server side of the mod
Read `git diff HEAD -- packages/orch/src` for these files, and each whole file where the diff is not enough:
`src/daemon/server/http-envelope.ts` (new), `src/daemon/server/rpc.ts`, `src/daemon/server/status-report.ts`,
`src/daemon/server/handlers/tool-gate.ts` (new), `src/daemon/server/handlers/write.ts`, `src/control/dispatch.ts`,
`src/daemon/client/protocol.ts`, `src/daemon/client/wire.ts`.
Find real defects only, each with a concrete input that goes wrong. Look at:
- The HTTP envelope: a request that arrives in many chunks, a body shorter or longer than `Content-Length`, two
  requests on one connection, a header block larger than a chunk, a client that closes early, a `/next` whose
  link is replaced by a newer `/next` for the same agent (which response gets the delivery, and does the old one end).
- `answer` and `attachRequest` in `rpc.ts`: can a delivery be written to a response that already ended, can a
  delivery be lost between two `/next` posts (the mod posts again only after it got one), and what resends it.
- `status-report.ts` `promptStatus` / `acceptPromptReport`: a prompt report with a delivery id that is unknown, a
  prompt with `delivery: null` while a dispatch run waits, two prompt reports for one delivery.
- `tool-gate.ts`: a request for an agent that does not exist, a `lock` ruling with a command that has quotes.
Write `claude-mod/findings/server-review.md`: one entry per defect as `path:line`, the input, what happens, and the
exact edit that fixes it. End with the entries ordered most serious first. Write `no defect found` for an area that is clean.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
