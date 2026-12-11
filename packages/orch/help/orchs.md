List the live leading orchs you are paired with: the harness sessions a human started, not the
agents orch spawned. Each row names the orch, its harness, space and host, and the project it
works in. Use a name or a project from this list with `orch message`.

    orch orchs
    orch orchs --json

A leading orch sees only the orchs the human paired it with, and may message only those. The
human, in their own terminal, sees every live leading orch, and pairs two of them by name, id
or project:

    orch orchs pair <orch> <orch>
    orch orchs unpair <orch> <orch>

`orch whoami` in an orch's terminal shows its name. A pair ends with `unpair`, or when either
orch is reaped. Only the human pairs: an orch that asks is refused.

A message from another orch lands as `mail.to_orch` says: by default typed into the input,
and a MESSAGE line on `orch monitor` while the user is in that orch's pane and its monitor is
open. An orch needs no monitor only to get mail.
`orch help message` has the whole route, and `orch message read <code>` for a cut line.
