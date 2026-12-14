# Monitor line grammar

`renderEventLine` in `packages/orch/src/notify/monitor.ts` renders one line from a notify event. The coordinate argument replaces the event space. An empty coordinate omits the space tag; otherwise it appears as `[<coordinate>]` with ANSI color escapes around it. The name is the first nonblank trimmed value of `event.name`, `event.agent`, or `<space>/agent-<short-key>`. The short key is the part after the final `:` when present, otherwise the whole key. With an empty coordinate, the fallback name is `/agent-<short-key>`.

For non-message lines, `<text>` is the event summary with whitespace collapsed to single spaces, trimmed, then with a leading `Q:` removed case-insensitively. It is truncated to `monitor.summary_chars`, whose default is `400`. The `...` tail marker is the `ELLIPSIS` constant in `packages/orch/src/text.ts`; it counts toward the limit. If the limit is at most the marker length, text is cut to the limit without a marker. Truncation does not split a UTF-16 surrogate pair. The state-change separator is `ARROW` from `packages/orch/src/util.ts`, whose value is `→`.

For transition events whose destination is not `done`, `error`, or `blocked`, an old state of `waiting` overrides the state-specific summary: it is `event.reason ?? event.task ?? "lock wait"`, with empty strings preserved. This applies to the line headed by the new state.

## DONE lines

Template: `DONE [<coordinate>] <name>: <text>  <old>→done`; omit the coordinate tag when empty. For a transition event, `<text>` is the first nonblank of `event.lastText`, `event.task`, or `state changed`. For a task event, it is `event.task`. Slots are from the coordinate argument, the resolved name, the relevant summary fields, `event.oldState`, and the literal destination `done` from `event.newState`.

## ASKING lines

Template: `ASKING [<coordinate>] <name>: <text>  <old>→asking (asked <askCount>x[; gave up])`; omit the coordinate tag when empty and omit `; gave up` unless `event.gaveUp` is true. `<text>` is `event.task ?? "agent is asking"`; an empty task is not skipped. Slots come from `event.oldState`, `event.askCount`, `event.gaveUp`, the coordinate argument, the resolved name, and `event.task`.

## ERROR lines

Template: `ERROR [<coordinate>] <name>: <text>  <old>→error`; omit the coordinate tag when empty. `<text>` is `event.lastError ?? event.task ?? "agent error"`; empty strings are not skipped. Slots come from the coordinate argument, the resolved name, those summary fields, and `event.oldState`; the destination comes from `event.newState`.

## EXITED lines

Template: `EXITED [<coordinate>] <name>: <text>  <old>→exited`; omit the coordinate tag when empty. `<text>` is `event.task ?? "state changed"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## IDLE lines

Template: `IDLE [<coordinate>] <name>: <text>  <old>→idle`; omit the coordinate tag when empty. `<text>` is `event.task ?? "state changed"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## WORKING lines

Template: `WORKING [<coordinate>] <name>: <text>  <old>→working`; omit the coordinate tag when empty. `<text>` is `event.task ?? "state changed"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## WAITING lines

Template: `WAITING [<coordinate>] <name>: <text>  <old>→waiting`; omit the coordinate tag when empty. For a transition event, `<text>` is `event.reason ?? event.task ?? "lock wait"`; empty strings are not skipped. Slots come from the coordinate argument, the resolved name, the relevant summary fields, `event.oldState`, and `event.newState`.

## BLOCKED lines

Template: `BLOCKED [<coordinate>] <name>: <text>  <old>→blocked`; omit the coordinate tag when empty. For a transition event, `<text>` is `event.task ?? "agent needs input"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, the relevant summary fields, `event.oldState`, and `event.newState`.

## ABORTED lines

Template: `ABORTED [<coordinate>] <name>: <text>  <old>→aborted`; omit the coordinate tag when empty. `<text>` is `event.task ?? "state changed"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## UNKNOWN lines

Template: `UNKNOWN [<coordinate>] <name>: <text>  <old>→unknown`; omit the coordinate tag when empty. `<text>` is `event.task ?? "state changed"`; an empty task is not skipped. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## CLOSED lines

Template: `CLOSED [<coordinate>] <name>: closed  <old>→closed`; omit the coordinate tag when empty. The summary is the literal `closed`; other slots come from the coordinate argument, the resolved name, and `event.oldState`.

## HARNESS lines

Template: `HARNESS [<coordinate>] <name>: <text>`; omit the coordinate tag when empty. `<text>` is `event.event` if `event.summary` is empty, otherwise `event.event` followed by one space and `event.summary`. Slots come from the coordinate argument, the resolved name, `event.event`, and `event.summary`. Harness lines have no state-change suffix.

## MESSAGE lines

Template: `MESSAGE <code>[ from <sender>]: <text>`; omit ` from <sender>` when `event.mail.from` is null. `<code>` is the first `-`-separated part of `event.mail.id`, which can be empty. `<text>` is `event.mail.text`, whitespace-collapsed, trimmed, and truncated as described above. The id and sender come from `event.mail.id` and `event.mail.from`.

## QUEUED lines

Template: `QUEUED [<coordinate>] <name>: <text>  <old>→queued`; omit the coordinate tag when empty. `<text>` is `event.task`. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## CLAIMED lines

Template: `CLAIMED [<coordinate>] <name>: <text>  <old>→claimed`; omit the coordinate tag when empty. `<text>` is `event.task`. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## FAILED lines

Template: `FAILED [<coordinate>] <name>: <text>  <old>→failed`; omit the coordinate tag when empty. `<text>` is `event.task`. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## CANCELLED lines

Template: `CANCELLED [<coordinate>] <name>: <text>  <old>→cancelled`; omit the coordinate tag when empty. `<text>` is `event.task`. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.

## UNRUNNABLE lines

Template: `UNRUNNABLE [<coordinate>] <name>: <text>  <old>→unrunnable`; omit the coordinate tag when empty. `<text>` is `event.task`. Slots come from the coordinate argument, the resolved name, `event.task`, `event.oldState`, and `event.newState`.
