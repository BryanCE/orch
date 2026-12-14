Run one shell command once no other holder runs it. You rarely type this: a harness rewrites
every command that matches `locked_commands.commands` into `orch lock`, so two agents never run
it at the same time. A lock only keeps holders apart: orchd rules on `gated_commands` and
`denied_commands` before a command gets here.

    orch lock -- 'bun test test/spawn.test.ts'

What each answer asks of you:
- `waiting for "<pattern>"`: another process runs that command. Let it wait.
- `gave up on "<pattern>"`: the command did not run. Do your other work, then run it again.
