# Command exit codes

A command that completes normally exits with code `0`. A command refusal, usage error, or unexpected failure is reported by the CLI boundary and exits with code `1`. A command can set a nonzero code after doing some work, as listed below.

| Verb | Exit code | When |
|---|---:|---|
| No verb, `status` | 0 | The default status view completes. |
| `whoami` | 0 | Caller identity is printed. |
| `orchs`, `orchs pair`, `orchs unpair` | 0 | The requested listing or pairing operation completes. |
| `monitor`, `events` | 0 | The stream ends normally or is interrupted and closed. |
| `questions` | 0 | The question listing completes. |
| `runs` | 0 | The dispatch history is printed. |
| `logs` | 0 | The requested diagnosis records are printed. |
| `dispatch` | 0 | The dispatch is accepted. |
| `message`, `message read` | 0 | The message operation completes. |
| `pipe` | 0 | The result is passed to the second agent. |
| `model` | 0 | The model change completes. |
| `wait` | 0 | The requested state is reached. |
| `result` | 0 | All requested results are available. |
| `result` | 1 | More than one target was requested and at least one result is missing. |
| `tail`, `peek`, `attach`, `session` | 0 | The requested agent output or session details are returned. |
| `queue add`, `queue load`, `queue list`, `queue history`, `queue cancel`, `queue edit`, `queue take-on`, `queue reap`, `queue intake` | 0 | The queue operation completes. |
| `work` | 0 | The assignment pass or daemon work request completes. |
| `review list`, `review approve`, `review reject` | 0 | The review operation completes. |
| `spawn`, `tile`, `council convene`, `council round`, `council message`, `council scores`, `council close` | 0 | The agent or council operation completes without a partial-spawn failure. |
| `spawn` | 1 | Any spawn remains pending, fails to place, or cannot reach its control plane. |
| `rename`, `restart`, `abort`, `detach`, `adopt`, `reap`, `focus`, `zoom`, `move`, `keys` | 0 | The requested agent operation completes. |
| `reset`, alias `new` | 0 | Reset completes and no requested model pin fails. |
| `reset`, alias `new` | 1 | One or more requested model pins fail. |
| `reload` | 0 | Every requested agent reloads. |
| `reload` | 1 | Any requested agent fails to reload. |
| `close`, alias `kill` | 0 | Every requested agent closes. |
| `close`, alias `kill` | 1 | The requested close count is not met. |
| `pane`, `pane list` | 0 | The pane listing completes. |
| `tab list`, `tab new`, `tab rename`, `tab close`, `tab focus` | 0 | The tab operation completes. |
| `space list`, `space create`, `space rename`, `space delete`, `space focus` | 0 | The space operation completes. |
| `daemon start`, `daemon stop`, `daemon status`, `daemon reload` | 0 | The daemon operation completes. |
| `daemon start` | 1 | The foreground daemon process exits nonzero. |
| `host list`, `host add`, `host key`, `host check`, `host forget`, `host serve` | 0 | The host operation completes. |
| `doctor` | 0 | No check reports failure. |
| `doctor` | 1 | Any check reports failure. |
| `update` | 0 | The update succeeds, or `--check` finds no update to apply. |
| `update` | 1 | The update operation fails. |
| `clean` | 0 | Cleanup completes. |
| `setup` | 0 | Setup completes. |
| `setup` | 1 | Setup reports an incomplete or failed setup. |
| `settings`, `settings models`, `settings thinking`, `settings skills`, `settings notify`, `settings notify list`, `settings notify add`, `settings notify remove`, `settings prompt`, `settings prompt list`, `settings prompt add`, `settings prompt remove`, `settings prompt clear`, `settings allow`, `settings disallow` | 0 | The setting operation or listing completes. |
| `models` | 0 | The model catalogue is printed or a model is selected. |
| `notify test` | 0 | Every configured notification sink accepts the test. |
| `notify test` | 1 | A sink refuses or fails the test. |
| `version`, `-V`, `--version`, `help`, `-h`, `--help` | 0 | Version or help text is printed. |
| `lock` | 0–255 | The held command's exit code is returned. |

All verbs above can also exit with code `1` when argument parsing fails, the daemon is unreachable, a grant is refused, or a command refuses to proceed. Unknown commands exit `1`. A command that throws an unexpected error also exits `1`.

## Codes outside verbs

| Cause | Exit code | When |
|---|---:|---|
| Usage error | 1 | Arguments do not match the command grammar, or a required value is missing. |
| Unreachable orchd | 1 | A command cannot reach the daemon it needs. |
| Refused grant | 1 | An approval is refused or a signer operation fails. |
| Interrupt | 130 | The process receives SIGINT without a command-specific graceful close. |
| Termination | 143 | The process receives SIGTERM without a command-specific handler. |
