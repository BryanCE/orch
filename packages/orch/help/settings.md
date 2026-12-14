Read or change orch's configuration. Bare `orch settings` prints every effective setting and
where its value came from (flag, local, global or default); on a terminal it opens the editor,
where `Tab` switches between the Local and the Global view. Two words set one key:

    orch settings fleet.max_agents_per_tab 6

Two files hold settings, both plain JSON the user may edit by hand. The global file,
`$ORCH_DIR/settings.json` (default `~/.orch/settings.json`), holds every setting and serves
every project on the machine. A local file, `.orch/settings.json` in a project's directory
(the `project.file` setting), holds that project's own values, and each key set there
overrides the global file's. A project is the directory a lead orch or the human runs orch in;
an agent belongs to its spawner's project, wherever it launches. A subdirectory is its own
project. Global-only keys, the ones about the machine, the install or orchd itself, live
only in the global file.

A write lands in the global file. `--local` writes this project's local file instead, so the
value holds here only; a global-only key is refused there. `--clear` removes a key so it falls
back: from the global file to the default, or with `--local` from the local file to the global
value. A setting that only some projects want, such as a linter, belongs in their local files.

    orch settings workers.verify_commands '["bunx oxlint"]' --local
    orch settings workers.verify_commands --clear --local

An agent may write only the keys the user allowed: by default `workers.verify_commands`
and `locked_commands.commands`. It writes with `--local`, so its write lands in its own
project's file and changes no other project. A refusal names the keys it may set. To widen
that, ask the user to run `orch settings allow <key>`. The global file is the user's alone.

Mail routing is three keys, one per direction, each `prompt`, `prompt-unless-focused` or
`events`: `mail.to_spawner` (a worker to the agent that spawned it), `mail.to_orch` (one
leading orch to another, with `orch message`), and `mail.to_worker` (every other mail).
`prompt` types the mail into the recipient's input; `events` makes it a MESSAGE line on
`orch monitor`; `prompt-unless-focused` types it unless the plexer shows the recipient's pane
now, and then makes it a MESSAGE line. Leading orchs list and message only the orchs the
human paired them with (`orch help orchs`). `monitor.on` picks the states `orch monitor` shows, and `monitor.summary_chars` is
where a line is cut; a cut message line names `orch message read <code>`, and
`retention.outbox_days` is how long that read works. `orch help message` has the whole route.

A council stops as `council.stop` says: `rounds` (the default) after `council.rounds` rounds,
or `score` when a round's mean reaches `council.target_score` or fails to rise for
`council.patience` + 1 rounds in a row. `council.context` is `keep` or `fresh`: `fresh` clears
each member's session before every round after the first. `orch help council` has the rest.

Reach for a subcommand to re-pick models (`models`), set thinking effort (`thinking`),
install skills (`skills`), or change where notifications go (`notify`). After `notify add`,
confirm delivery with `orch notify test`.
