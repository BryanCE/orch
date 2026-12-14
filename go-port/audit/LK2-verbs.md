# LK2: CLI verbs and flags, TypeScript against Go

## Differences first

No registry differences found. Go's `internal/commands/registry.go` exposes `orchd.CLI().Commands` and `GlobalFlags`; `CLIJSON` is generated from the TypeScript command registry. Thus Go has the same command names, aliases, flag specs, summaries, nesting, and order. Neither registry defines flag defaults as data. Defaults stated in prose below are help-text/runtime defaults, not parser defaults. Go registers no verb absent from TypeScript.

## Global flags

| Flag | Type | Default | Help |
|---|---|---|---|
| `--help`, `-h` | none | unset | Print this command's help. |
| `--json` | none | unset | Machine-readable output. |
| `--stale-ok` | none | unset | Run against a daemon whose code hash differs from the installed build. |

In the table, `none` means arity none, `one` means one value, and `many` means repeatable values. A dash means no flags. Unless a help line states a default, the registry declares no default. Go is `same` for each row because it consumes this generated spec.

| Verb | Aliases | TypeScript flags: type / default | Go flags | TypeScript help line | Comparison |
|---|---|---|---|---|---|
| status | — | `--capacity` none; `--human` none; `--all` none; `--space` one; `--agent` one; `--only` one; `--hide` one; `--live` none | same | Fleet table with cost and context. The default command. | same |
| whoami | — | — | same | Who orch sees as the caller in this terminal. | same |
| orchs | — | — | same | The live leading orchs you are paired with, and the project each works in. The human sees every one. | same |
| orchs pair | — | — | same | Let two leading orchs list and message each other. The human runs it. | same |
| orchs unpair | — | — | same | End the pair of two leading orchs. The human runs it. | same |
| monitor | — | `--agent` many; `--all` none; `--only` one; `--hide` one; `--since-seq` one; `--once` none | same | Push stream of the states an orch acts on. Arm it as a Monitor, one per caller. | same |
| events | — | same as monitor | same | Every state transition, mid-turn flips included. | same |
| questions | — | `--all` none | same | Agents blocked on a question. | same |
| runs | — | `-n` one | same | Dispatch history, newest first. | same |
| logs | — | `--since` one; `--level` one; `--agent` one; `--dispatch` one | same | Structured diagnosis records. `--json` emits raw records. | same |
| dispatch | — | `--file` one; `--with` many; `--keep-context` none; `--rename` one; `--raw` none; `--model` one; `--thinking` one; `--harness` one; `--steal` none; `--space` one | same | Send a task onto a clean session. Durable. | same |
| message | — | `--all` none; `--steal` none; `--space` one | same | Put text in front of an agent: your worker, your lead, or a paired orch. | same |
| message read | — | — | same | The full text of a message sent to or by you, by the code its monitor line names. | same |
| pipe | — | — | same | Hand the first agent's result to the second. | same |
| model | — | `--no-wait` none; `--steal` none; `--space` one | same | Change the model. | same |
| wait | — | `--status` one (help default: `done`); `--timeout` one (no default in registry) | same | Block until one agent reaches a state. | same |
| result | — | `--steal` none | same | Each target's result. `--json` prints one array, one entry per target. | same |
| tail | — | `-n` one (default: `counts.tail` per help) | same | Last session entries. | same |
| peek | — | `-n` one (default: `counts.peek` per help) | same | What is on the pane screen now. | same |
| attach | — | — | same | Watch and type into an agent's live screen, wherever it runs. The detach key leaves it running. | same |
| session | — | — | same | Session path and stats. | same |
| queue | — | — | same | Durable task queue. | same |
| queue add | — | `--agent` one; `--pack` one; `--space` one; `--lane` one; `--harness` one; `--model` one | same | Add a task and print its id. | same |
| queue load | — | same as queue add | same | Add one task per '## ' section of a plan file, in file order. Text above the first section starts every task. | same |
| queue list | — | — | same | Queued, claimed, and settled tasks. | same |
| queue history | — | — | same | Completed, failed, and cancelled tasks. | same |
| queue cancel | — | — | same | Cancel an unclaimed task. | same |
| queue edit | — | — | same | Replace an unclaimed task's text. | same |
| queue take-on | — | `--agent` one | same | Claim a task for an agent now. | same |
| queue reap | — | — | same | Delete a settled task. | same |
| queue intake | — | `--close` none; `--agent` one | same | Pull queued tasks into an agent. | same |
| work | — | `--pass` none | same | Assign queued tasks to idle agents. | same |
| review | — | — | same | Review finished worktree agents. | same |
| review list | — | — | same | Finished worktree agents with commits ahead of their base. | same |
| review approve | — | — | same | Land the branch on its base, close the agent, remove the worktree. | same |
| review reject | — | `-m` one | same | Re-dispatch feedback into the same worktree. | same |
| spawn | — | `--tab` one; `--model` many; `--dir` one; `--thinking` one; `--host` one; `--harness` many; `--form` one; `--plexer` one; `--space` one; `--prompt` many; `--file` many; `--with` many; `--tasks` one; `--read-only` none; `--out` many; `--lane` one; `--worktree` none; `--worktree-provider` one | same | One fleet, one command. The names are the agents. | same |
| tile | — | `--model` one; `--dir` one; `--thinking` one; `--harness` one; `--plexer` one; `--worktree` none; `--worktree-provider` one | same | Add one named agent to an existing tab. | same |
| council | — | — | same | Agents on different models review one subject and score it, round by round. | same |
| council convene | — | `--prompt` one; `--with` many; `--model` many; `--harness` many; `--thinking` one; `--dir` one; `--form` one; `--plexer` one; `--space` one; `--tab` one | same | Launch the members read-only and send them round 1. Names no member: the council.models lineup. | same |
| council round | — | `--with` many; `--dir` one | same | Send the next round onto each member's conversation. The text says what changed. | same |
| council message | — | `--dir` one | same | Message every member still writing the current round, mid-round. A ruling the members must hold to. | same |
| council scores | — | `--dir` one | same | Each member's score for each round, with what its runs cost. | same |
| council close | — | `--dir` one | same | Close the council and every member still running. | same |
| rename | — | `--pane` none; `--steal` none | same | Set the agent name. `--pane` sets the border label. | same |
| reset | `new` | `--all` none; `--model` one; `--thinking` one; `--steal` none | same | Fresh session, same agent (alias: new). | same |
| reload | — | `--all` none; `--steal` none | same | Live-reload code after a rebuild. | same |
| restart | — | `--all` none; `--harness` one; `--model` one; `--form` one; `--steal` none | same | Relaunch the harness process. | same |
| close | `kill` | `--all` none; `--stream` none | same | Close (alias: kill). | same |
| abort | — | — | same | Cancel the current turn, then message the text. | same |
| detach | — | `--steal` none | same | Release the lease. The agent keeps running. | same |
| adopt | — | `--all` none; `--steal` none | same | List orphans, or take the named ones. | same |
| reap | — | `--dead` none | same | Delete an agent record. | same |
| grant | — | — | same | Approve an action an agent was refused. | same |
| grant list | — | — | same | What is waiting for approval. | same |
| grant test | — | — | same | Check that your signer works: sign a request that approves nothing. | same |
| lock | — | — | same | Run a locked or gated command once orchd allows it. | same |
| focus | — | `--steal` none | same | Jump the user's view to that pane. | same |
| zoom | — | `--zoom` none; `--no-zoom` none; `--steal` none | same | Zoom the pane full-tab. Default: flip. | same |
| move | — | `--tab` one; `--split` one; `--new-tab` none; `--label` one; `--steal` none | same | Move a pane to another tab. | same |
| keys | — | `--steal` none | same | Send raw keys. | same |
| pane | — | — | same | Raw panes, for scripts. | same |
| pane list | — | `--all` none | same | List panes. | same |
| tab | — | — | same | Tab management. | same |
| tab list | — | `--all` none | same | List tabs. | same |
| tab new | — | `--label` one; `--space` one; `--dir` one | same | Create a tab. Prints the root pane id. Never steals focus. | same |
| tab rename | — | `--steal` none | same | Relabel a tab. | same |
| tab close | — | `--steal` none | same | Close a tab. | same |
| tab focus | — | `--steal` none | same | Jump the user's view to that tab. | same |
| space | — | — | same | orch's own grouping of related work. | same |
| space list | — | — | same | List spaces by name. | same |
| space create | — | — | same | Create a space, and its home where one can be held. | same |
| space rename | — | — | same | Rename a space, and its home where it has one. | same |
| space delete | — | — | same | Delete an empty space, closing its home. | same |
| space focus | — | — | same | Focus a space's home. | same |
| daemon | — | — | same | The resident daemon (orchd). | same |
| daemon start | — | `--fg` none (alias `--foreground`) | same | Spawn orchd detached. | same |
| daemon stop | — | `--yes` none (alias `-y`) | same | SIGTERM the daemon that holds this ORCH_DIR's lock. Ends every agent it holds. | same |
| daemon status | — | — | same | pid, uptime, code hash, transport, held agents, and subsystem health. | same |
| daemon reload | — | `--yes` none (alias `-y`) | same | Re-exec the daemon on the freshly installed code. Ends every agent it holds. | same |
| host | — | — | same | Other machines orch runs agents on, and the SSH link to each. | same |
| host list | — | — | same | Each configured host, its link, and when it was last seen. | same |
| host add | — | `--dest` one; `--port` one; `--shell` one | same | Add a host: confirm its key, and get the line that lets orch in. | same |
| host key | — | — | same | Print the authorized_keys line that lets orch into a host. | same |
| host check | — | — | same | Bring a host's link up and say which machine answered. | same |
| host forget | — | — | same | Forget which machine a host name meant, after that machine was replaced. | same |
| host serve | — | `--origin` one | same | The far end of a link. orchd runs it over ssh. | same |
| doctor | — | `--fix` none; `--yes` none (alias `-y`) | same | Check the install and fix it. | same |
| update | — | `--check` none; `--yes` none (alias `-y`) | same | Install the newest orch on your release channel, then restart orchd on it. Ends every agent orchd holds. | same |
| clean | — | `--all` none; `--worktrees` none | same | Remove dead agent dirs and orphaned worktrees. | same |
| setup | — | `--harness` one; `--plexer` one; `--model` many; `--runtime` one; `--yes` none (alias `-y`); `--install` none; `--no-install` none; `--copy` none; `--skills` none; `--no-skills` none; `--refresh` none; `--smoke` none | same | Onboarding wizard. | same |
| settings | — | `--harness` one; `--plexer` one; `--local` none; `--clear` none; `--host` one | same | Every effective setting and its source. | same |
| settings models | — | `--harness` one; `--model` one; `--refresh` none; `--host` one | same | Re-pick, per harness: launch model, picker quicklist, and the launchable set. | same |
| settings thinking | — | `--harness` one; `--clear` none; `--host` one | same | Thinking effort for every launch, independent of the model. | same |
| settings skills | — | `--skills` none; `--no-skills` none; `--store` one; `--link` one; `--host` one | same | Turn the skill install on or off and choose where it writes. | same |
| settings notify | — | `--host` one | same | The sinks orchd delivers notifications through. | same |
| settings notify list | — | `--host` one | same | Each sink, the states it fires on, and where it delivers. | same |
| settings notify add | — | `--only` one; `--host` one; `openFlags: true` | same | Record one sink. A sink already configured is replaced, keeping fields this call does not name. | same |
| settings notify remove | — | `--host` one | same | Stop delivering through that sink. | same |
| settings prompt | — | `--local` none; `--host` one | same | The entries orch puts in the header of every task it gives an agent, on every harness. | same |
| settings prompt list | — | `--local` none; `--host` one | same | Each entry of this level's file, numbered. | same |
| settings prompt add | — | `--local` none; `--host` one | same | Add one entry at the end. An entry already there is not added again. | same |
| settings prompt remove | — | `--local` none; `--host` one | same | Remove entry `<n>`, as list numbers it. | same |
| settings prompt clear | — | `--local` none; `--host` one | same | Drop every entry this level adds. A file you named stays on disk. With `--local`, the project falls back to the global entries. | same |
| settings allow | — | `--host` one | same | Let an agent write that setting with orch settings. | same |
| settings disallow | — | `--host` one | same | Make that setting the human's alone again. | same |
| models | — | `--harness` one; `--preferred` none; `--search` one; `--pick` one | same | Every model each harness can run. | same |
| notify | — | — | same | Fire every notification sink. | same |
| notify test | — | `--state` one | same | Send a synthetic transition through each configured sink. | same |
| version | `-V`, `--version` | — | same | Installed version. | same |
| help | `-h`, `--help` | — | same | This map, or one command's detail. | same |

## Five implementation parsing checks

- `spawn`: TS `commands/spawn/flags.ts` and Go `internal/commands/spawn/flags.go` both call the registry parser, then read the declared flags into equivalent fields; both validate `--form`, `--lane`, and worktree provider, and preserve repeated values for `--model`, `--harness`, `--prompt`, `--file`, `--with`, and `--out`.
- `status`: TS `commands/status/options.ts` and Go `internal/commands/status/options.go` parse `status`, reject positionals, then consume the same declared booleans and values (`--agent`, `--only`, `--hide`, `--space`).
- `wait`: TS `commands/lifecycle/index.ts` and Go `internal/commands/lifecycle/index.go` both read `--status` with `done` as the command-level default, validate the state, read `--timeout`, and require a target.
- `model`: TS `commands/control.ts` and Go command implementation parse `model`, consume `--json`, governance flags (`--steal`, `--space`), and require the two positionals. No extra parser flag is accepted by either side.
- `clean`: TS `commands/clean.ts` and Go `internal/commands/clean.go` use the registry-backed parser and the same `--all` and `--worktrees` switches; both reject positionals.

