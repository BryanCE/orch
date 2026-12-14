# Monitor and event lines

`orch monitor` and `orch events` print one text line for each event they render. Both use `renderEventLine` in `src/notify/monitor.ts`. The daemon's `watch` stream uses the same renderer. Event filtering happens before rendering.

The renderer replaces the event's space with the supplied plexer coordinate, or the empty string when there is no coordinate. It does not resolve a coordinate to a configured label. Messages are the exception: their line is built from mail and does not use the coordinate.

## Agent and space labels

For non-message lines, the leading title is `<STATE> [<space>] <agent>: <summary>`. The square-bracketed space is omitted when empty. The space tag is colored using its stable palette ANSI color. `<STATE>` is the uppercased, whitespace-collapsed `newState`, or `UNKNOWN` if it is absent. `<agent>` is the first nonblank value among `name`, `agent`, and the fallback `<space>/agent-<key suffix>`. The fallback suffix is the part after the final colon in `key`, or all of `key` if there is no colon.

Before it is cut, a summary has whitespace collapsed to single spaces, is trimmed, and has a leading `Q:` and following whitespace removed without regard to case. `monitor.summary_chars` is the maximum length retained; `truncate` cuts longer text. The setting applies to notification summaries and message text.

## Event lines

| Event kind | Line grammar and fields |
|---|---|
| `transition` | `<title>  <oldState>→<newState>`. The title summary is the report text when entering `done`, falling back to `task` and then `state changed`; when entering `error`, `lastError`, `task`, then `agent error`; when entering `blocked`, `task` then `agent needs input`; when entering `waiting` or leaving `waiting`, `reason`, `task`, then `lock wait`; otherwise `task` then `state changed`. |
| `asking` | `<title>  <oldState>→asking (asked <askCount>x[; gave up])`. The title summary is `task` or `agent is asking`. The `; gave up` suffix appears only when `gaveUp` is true. |
| `closed` | `<title>  <oldState>→closed`. The title summary is `closed`. |
| `task` | `<title>  <oldState>→<newState>`. The title summary is the task text. |
| `harness` | `<title>`. The title summary is `<event> <summary>`, or just `<event>` when `summary` is empty. |

The title summary in each grammar is cut at `monitor.summary_chars` after normalization. The transition suffix is not cut.

## Message lines

`MESSAGE <code>[ from <name>]: <text>`

`<code>` is the first hyphen-separated group of the mail `id`. ` from <name>` is omitted when `from` is null. `<text>` is whitespace-collapsed and trimmed, then cut at `monitor.summary_chars`. `orch message read <code>` prints the full message when the displayed text was cut.

## Differences in the Go port

None.
