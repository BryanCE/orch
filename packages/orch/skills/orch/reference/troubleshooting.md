# Facts that bite

Find the message or symptom below. Where this file and `orch help` disagree, help is right.

## Stuck agent

`orch status` shows `working` on one task with a flat cost for minutes. A steer waits for the
running tool call to return, so abort it: in the `orch abort` text, name the slow step and give
the faster route. A headless agent has no pane to abort: `orch restart <name>`.

## Stalled spawn

`STALLED <handle>  <name> - never came up; try: orch restart <name>` means
`timeouts.spawn_attach_ms` ran out before the agent's bridge attached or its start report
landed. Spawn exits 1 and the other agents are fine. The task stays queued and lands on
attach, with no model set. An agent that `orch status` later shows idle had a slow harness:
give it the model `orch settings` names for its harness, with `orch model`. One that stays stalled gets its harness startup checked,
then `orch restart <name>`.

## Queued dispatch

`Queued for <agent> (dispatch <id>): orchd delivers it when <agent> takes input` is a normal
result, not a failure. orchd holds the write and the agent has not taken it yet. A message to an
agent that is mid-turn or has no monitor armed is always queued. An agent with a bridge is still starting or redialing, and orchd
delivers the write when the bridge attaches. An agent orch types into got the text in its input and
has not submitted it yet, because it is mid-turn. Move on either way. A harness with neither gives no
start-up signal, so spawn warns that it is UNVERIFIED; `orch status` shows when it is ready.

`Sent to <agent> (... <id>): <agent> sends no receipt` means the text reached the agent's
input or its monitor, and the agent reports nothing back. Do not chase it: a reply comes when
the agent reads it.

## Model refusals

Each refusal names a spec to paste or the `orch models --harness <harness>` that lists the
rest. A model outside `models.allowed.<harness>` is the user's choice, so ask the user.
`orch help model` covers the rest.

## Ambiguous targets

`Ambiguous target "<t>": it matches N agents, so nothing was done.` lists each candidate key.
Address the one you mean by its key (`orch status --json`, `.rows[].key`), then `orch rename`
the collision away.

## `orch status --json`

Three row fields settle arguments. `cwd` is the directory the agent works in. `dispatchId`,
compared with the id `orch dispatch` printed, proves the agent runs your prompt.
`bridgeAttached` says whether a dispatch delivers or queues. Read `state` for what the agent is
doing, since `backendStatus` comes from the plexer and lags. `orch help status` lists every
field.

## Daemon

`orch daemon status` asks orchd directly, so trust it over a pid file. After a daemon restart
the bridges reconnect on their own and the fleet keeps its agents. Check `orch status`, then
carry on. A hung daemon gets `orch daemon stop`, then `orch daemon start`.

`daemon hash=... differs from installed hash=...` means the CLI and orchd run different builds.
Run `orch daemon reload` to put orchd on the installed code, and leave `--stale-ok` for the
user.

## Spaces

Reads default to your space. A housekeeping refusal outside it means that item is not yours:
skip it.

## Repair

`orch doctor` diagnoses, and `orch doctor -y` applies every fix. `orch clean` belongs to the
human's shell and removes leftovers of dead agents: `--all` deletes their records and history,
`--worktrees` clears orphaned worktrees. `orch reap --dead` deletes every provably dead agent
without asking.
