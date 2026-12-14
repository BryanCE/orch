Put text in front of a running agent. It is the one way to talk to an agent mid-run, along any
edge orchd knows:

- down: an agent you hold, such as a worker you spawned. The drive gate rules, as on dispatch:
  an agent a live foreign holder leases is refused unless the operator passes `--steal`.
- up: your lead, the agent holding your lease, else the one that spawned you.
- across: another leading orch, a harness session a human started. The human must have paired
  the two of you, from their own terminal: `orch orchs pair <orch> <orch>`.

Anything else is refused.

    orch message api-routes "Keep the handler in routes/v2."
    orch message api-routes,api-types "Rebase on main before you go on."
    orch message --all "Stop at the end of this step and report."
    orch message billing-api "I changed the invoice schema. Pull before you touch it."

Name a target by its name, id or label. A paired leading orch can also be named by the project
it works in: a path, or the directory's name. A target that names several orchs is refused with
the list. `--all` is operator-only: every live agent you hold.

It lands as the agent's next prompt when the agent is idle, and at its next tool-call boundary
mid-turn. Where it goes is a setting per edge: `mail.to_worker` down, `mail.to_spawner` up,
`mail.to_orch` across.
- prompt: typed into the agent's input.
- prompt-unless-focused: the same, unless the human is in that agent's pane and it has
  `orch monitor` open. Then it comes to the monitor as a MESSAGE line instead, so it never
  mixes with a line the human is typing.
- events: always a MESSAGE line on `orch monitor` and `orch events`, never the input.

A message down to an agent that is asking a question is its answer: reply with the option number
when the question offered choices. The delivery line names it an `answer`.

Every message opens with who sent it and how its recipient replies:

    [from api-routes; reply: orch message api-routes "<text>"] ...

A worker runs no orch verb, so it reads the way it has: `reply: orch_send to <sender>` when
`fleet.worker_peer_tools` is on, else `your final reply reaches it` when the sender is its lead,
else the sender alone.

A MESSAGE line holds `monitor.summary_chars` of the text. A longer one is cut, and its line opens
with the command that prints all of it:

    MESSAGE (read all: orch message read 42447aaf) [from lead-h16tjo02; ...] ...
    orch message read 42447aaf

Read the whole text before you act on a cut line. The code is the start of the message id; give
more of the id when a code names two messages. `--json` prints `{"id","text"}`. Only the sender
and the recipient may read a message, and orchd keeps it for `retention.outbox_days`.
