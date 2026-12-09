# Grants and settings across hosts

The human controls work from wherever they sit. An agent on a linked host, or a setting on one,
feels exactly like a local one: same commands, same messages, same prompts. The only thing the
human ever adds is where, once: `--host <host>`.

## Rules come from where the work runs

A host resolves an agent's rules from its own global `settings.json` with its own copy of the
project's `.orch/settings.json` on top. orchd does this today through `settingsFor` on the
agent's project (`src/daemon/server/project-settings.ts`). Nothing about it changes, and no
settings cross between hosts to decide a ruling. The same repo checked out on two hosts has two
project files; each host reads the one beside the code its agent works on.

## Decisions come from where the human is

An agent with an origin (`agent_origins.asked_by_host_id`, inherited by the agents it spawns)
has its grant decided on its origin host. An agent with no origin is decided on its own host,
as now.

1. The host running the agent gates the command with its own rules and its own `tool-gate`.
   For an agent with an origin it records the request as the origin's and refuses with the
   same text as a local refusal: `orch grant <id>`.
2. It pushes the request to the origin at once, over the events the link already carries.
   Request ids are unique across every host the origin sees, so `orch grant <id>` never asks
   which host.
3. On the origin, `orch grant`, `orch grant <id>` and `orch grant list` show remote requests
   beside local ones, each labelled with its host (Rule 20). The notifier announces them as it
   announces local ones.
4. The origin decides with its own guard: the operator check, orch's own answer or garm's
   challenge, PIN and signature check against the human's key there.
5. The origin sends the decision, for that exact action with its expiry, as `peer-grant`. The
   running host takes it only from the agent's origin (`requireOriginPeer`) and records it; the
   agent's retry spends it once, as it spends a local grant.
6. With the link down, `orch grant <id>` on the origin says the host is offline and when it was
   last seen.

Law: `laws/Operator.bend` gains the row that a grant may be decided by the operator of the
agent's origin host, vouched for by that host's orchd over the link.

## Settings on a linked host

`orch settings --host <host>` reads and writes that host's global `settings.json`, in every
form `orch settings` has: a key, a key and value, `--clear`, and the editor. It looks and
behaves as local `orch settings` does; the editor names the host it edits.

orchd writes every setting, local and remote. The CLI only asks. The one exception is
`orch setup`, which writes before orchd runs.

### How

- `settings-read {host, project}`: orchd answers the install file's path and text, and the
  project file's path and text when `project` names one. With `host`, this orchd asks that
  host's orchd over the link and answers for it.
- The CLI builds its settings managers over that snapshot, in memory. Every writer and the
  editor run unchanged against them: a write lands in the snapshot, validated as it is now.
- `settings-write {host, file, base, next}`: after each verb, and after each editor save, the
  CLI sends each file it changed: the text it read and the text it made. orchd parses both,
  takes the changed leaves, applies them to the file as it is now under the storage lock,
  validates with that file's schema, writes, reloads, and answers the new text. Two writers on
  different keys never lose each other's change.
- orchd rules on the changed keys, never the CLI: the operator writes any writable key; an
  agent writes only keys `agents.writable_settings` allows, and only its project file.
- With `host`, the caller must be the operator here. This orchd forwards the write; that host
  takes it from the linked orchd, which ruled on it, and refuses `grants.*` with what to run
  there instead.
- `orch host add` writes `hosts.<name>` through the same call.
- The probes a verb uses (`settings models`, `notify add`, `harness-files-sync`, skills) run on
  the host whose settings they change.

Not in this job: `--local --host`, a linked host's project files.

## Open

- How the running host makes request ids unique across the origin's view.
