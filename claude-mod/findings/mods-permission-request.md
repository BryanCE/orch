# `classic.PermissionRequest`

All citations and quotes refer to `scratchpad/mods-types/claude-code.d.ts`.

## Event, input, output, and `next(e)`

- `ClassicEventOf` is the classic-hook event map: `1758–1784` says the event name is the settings-hook name under `classic` and “Each fires wherever the engine runs the classic hook, whether or not any settings hook is configured,” and is received by `*`, `classic.*`, or a named hook. The full map comment at `1768–1776` says `e` is the whole stdin input, including `transcript_path` and `cwd`, and gives the chain: “[managed settings hooks, ...hooks modules, the other settings hooks as core]”. It notes `classic.PreToolUse` alone differs.
- `on("classic.PermissionRequest", handler)` is the event-specific spelling allowed by `ClassicEventOf`/`EventName` and `On` (`5276–5278`, `9792–9798`); the file does not give that exact registration as an example. The hook receives `ClassicHookInputs['PermissionRequest']`, whose input is `PermissionRequestHookInput` (`1791–1794`, `10849–10855`): `hook_event_name: 'PermissionRequest'`, `tool_name`, `tool_input`, optional `permission_suggestions` and `mcp_server`.
- The classic result is `ClassicResultOf['classic.PermissionRequest']`, the event-specific subset `Pick<ClassicResult, ...>` (`1884–1920`); its only event-specific field is `decision` (`1903`). `ClassicResult.decision` is the `PermissionRequestDecision`, mapped to `hookSpecificOutput.decision` in the classic JSON output (`1848–1854`). The full `ClassicResult` comment (`1796–1806`) says settings hooks fold into this output (last write wins; contexts concatenate), and a module hook returns `next(e)`, a copy with fields changed, or its own.
- `next(e)` continues down the classic chain from that hook; the chain order is the quote above. Its result is the event-specific `ClassicResultOf` (`1909–1920`). In a test event, the test's `on('classic.<Event>')` hook is the bottom because “No settings hook runs beneath” it (`24060–24065`). The file does not specify the concrete default object/value returned by core when no settings hook answers; it specifies only the result type, where `decision` is optional.

## Relation to the visible permission dialog; a pending hook

- The file says classic hooks fire wherever the engine runs them (`1758–1766`), but **does not say whether `classic.PermissionRequest` runs before the permission dialog is drawn or while it is visible**. It also does not say whether the dialog remains open while this event's hook is pending, or whether answering the dialog specifically abandons that pending hook.
- The `Next.signal` comment (`9466–9473`) does state: “Aborts when the call this dispatch belongs to is abandoned: the user interrupted, a hook above settled first, or this hook ran out of budget. Anything the hook started (timers, requests) should stop on it. It is an AbortSignal of the plugin's own environment, driven by the chain's.” `HookBudget.lingerMs` (`7709–7715`) says a hook may keep running after that signal aborts; after that it is reported as lingering and “the dispatch had already gone on without it when the signal aborted.” The type file does not connect a person's answer to the visible permission dialog to this abandonment rule, or state that a person answering settles this event's pending hook.

## Budget while awaiting `$.http.fetch`

- The complete timing comment is `7672–7688`. It says a hook's budget counts its own time; the clock stops while `next(e)` or any `$` call is in flight (except `$.clock` waits). It explicitly grants 20 minutes to `tool.call`, `tool.check`, `tool.judge`, `tool.run`, and `classic.PreToolUse`—**not** `classic.PermissionRequest`. A `$.http.fetch` that is in flight is a `$` call, so its elapsed time does not consume the hook's own-code budget, even if it lasts minutes.
- `HookBudget.ms` is `10_000` per dispatch (`7690–7697`); `catchMs` is `1_000` (`7698–7708`); `lingerMs` is `5_000` (`7709–7715`). No special total elapsed-time limit is stated for `classic.PermissionRequest` or for a `$` call that remains in flight.
- The generic `Next.budget` comment (`9509–9528`) says it reads how much time is left, and `HookBudget` defines what the clock counts. The `On` comment (`9792–9798`) repeats that waits on `next` and `$` are free. The `@see HookBudget` at `18896` says its `ms` counts the hook's own code, “never a wait.”

## Permission answers

The event input may carry `permission_suggestions`; the decision's `updatedPermissions` has the `PermissionUpdates` shape (`10839–10897`). Exact mod-hook result shapes:

- Allow this call without adding rules (one time): `{ decision: { behavior: 'allow' } }`
- Allow and add the event's suggested rules: `{ decision: { behavior: 'allow', updatedPermissions: e.permission_suggestions } }` (when suggestions are present)
- Deny with a message: `{ decision: { behavior: 'deny', message: 'Not allowed' } }`

`PermissionRequestDecision` (`10830–10846`) allows `behavior: 'allow'` with optional `updatedInput` and `updatedPermissions`, or `behavior: 'deny'` with optional `message` and `interrupt`. `PermissionUpdate` (`10860–10891`) has `addRules`, `replaceRules`, or `removeRules`, each with `rules`, `behavior: 'allow' | 'deny' | 'ask'`, and a destination (`userSettings | projectSettings | localSettings | session | cliArg`). `PermissionRuleValue` is `{ toolName: string; ruleContent?: string }` (`10855–10859`).

## Headless `-p`

The file does **not** state whether `classic.PermissionRequest` fires in `-p`, or specify a concrete no-hook answer for that event. It does say `$.ui.ask` rejects in a `-p` run because “no one to ask” (`3160–3176`). For a `tool.check` ask, its result comment says an ask goes to “the mode's decider, or to a person,” and where nobody can be asked “it is a deny” (`20629–20680`). `ToolCheckInput.approver` is `host | person` (`20605–20611`); those statements do not explicitly describe the no-hook `classic.PermissionRequest` case in `-p`.

## Test notes

Full note at `24183–24192`:

> `$.tool.call` on a test's `$`: a call as the engine raises one, `agentId` the loop it runs in (a subagent's, a teammate's); left out, the main loop.
>
> A hooked `tool.check` runs as for a background subagent: a test's `classic.PermissionRequest` answers an ask; no test plays a person's yes. A test states `isReadOnly` on `$.tool.check`; `$.ui.ask` states its own.
