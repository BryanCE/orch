# AskUserQuestion in the mods API

## Every mention of `AskUserQuestion`

- **L1494-1495** (Box blur restriction): “It is refused in `BesidePrompt`, `AskUserQuestion`, `Ask`, `Backdrop` and `Underlay.”
- **L3165-3179** (`$.ui.ask`):
  > Asks the user `question` in the engine's own AskUserQuestion dialog and resolves to the label they chose, or the text typed under "Other".
  > A `tool.call` of `AskUserQuestion` through the hooks that hear it (Tier), drawn by `ui.render` on `AskUserQuestion`; a multi-select answer is comma-joined. Rejects when dismissed, and in a `-p` run (no one to ask).
  > `@param question` the question, ending in a question mark
  > `@param options` 2-4 option labels, or `{ options, header, multiSelect }`
  > `@returns` the label chosen, the chosen labels comma-joined, or free text typed under "Other" (so compare it with the labels exactly)
  > `ask: (question: string, options?: readonly string[] | AskOptions) => Promise<string>`
- **L14186** (`RenderComponent`), full type line:
  > `export type RenderComponent = 'AskUserQuestion' | 'Ask' | 'UserMessage' | 'AssistantMessage' | 'CodeBlock' | 'ToolUse' | 'ToolResult' | 'ToolGroup' | 'ToolProgress' | 'CommandOutput' | 'Spinner' | 'TurnDuration' | 'InfoNotice' | 'Welcome' | 'SessionMode' | 'PromptHint' | 'StatusLine' | 'Placeholder' | 'AbovePrompt' | 'AbovePromptList' | 'BesidePrompt' | 'BesidePromptList' | 'AgentRow' | 'CommandRow' | 'ContextMenu' | 'Pane' | 'Placed' | 'Backdrop' | 'Underlay' | 'UnderlayList';`
- **L14638-14670** (`RenderPropsOf.AskUserQuestion`), full entry:
  > The dialog the AskUserQuestion tool opens.
  > A tree for it holds the engine's node once, nothing below it, in at most 12 rows on the terminal and 48 on desktop, vscode and mobile, counted at 40 columns; Markdown on those three alone; no size or place on any. It is drawn above the dialog, a wrapper's border or padding around the tree's own part only.
  > Raised on every attached surface.
  > `AskUserQuestion: {`
  > The name of the tool whose call opened the dialog (`AskUserQuestion`).
  > `tool: string;`
  > The tool's `questions` input, as the dialog will draw them; a rewrite must still fit the tool's schema or what it received is drawn. Claude Code's own confirmations are drawn as asked, whatever a rewrite says.
  > `questions: unknown[];`
  > The call's `metadata.source` (who asked) when the model gave one. Analytics only; never drawn.
  > `metadataSource?: string;`
  > The ask's id: where a call asks, the one `tool.call` carried in its session. Absent where none was sent. Read-only; left out, it is kept.
  > `tool_use_id?: string;`
- **L20899-20911** (`ToolInfo` comment/example): “One exception: under Code Mode's opt-in, the engine's raise leaves the mode's own tools, `REPL` among them, out of `next(e)`, and no answer removes them. It lists the tools that scripts call, Glob and Grep among them, and one left out is gone from scripts too.” Example: `on('tool.list', async ($, e, next) => { const listed = await next(e); return listed.value === undefined ? listed : { value: listed.value.filter(t => t.name !== 'AskUserQuestion') } })`.

## `tool.call` input

**L1521-1551** defines `BuiltinToolInputs` as an empty augmentable interface: “empty until a declaration file adds entries”; the build lays the tool set beside the mod from `claude-code-tools/index.d.ts` and its input schemas. **L20308-20320** defines the envelope as a discriminated union of built-in and MCP tool inputs; **L20322-20334** says tool arguments are spread beside `tool`, and a literal tool name narrows the input schema. This type file itself does not declare the `AskUserQuestion` input schema or state the types of its `questions`, each `question`, `header`, `options`, or `multiSelect` fields.

The render props only say `questions: unknown[]` (**L14658**) and the dialog receives that input to draw. `AskOptions` (**L1059-1073**) is specifically the input to `$.ui.ask`, not the `AskUserQuestion` tool: its `options?: readonly string[]`, `header?: string`, and `multiSelect?: true` fields do not establish the tool input's field types. No `answers` field or answer-record schema for `AskUserQuestion` is stated in this file.

## Answering a tool call in a hook

**L20371-20476**, `ToolCallResult<Name>`, is the full result union. For a hook's own successful answer, `result` is `ToolResultOf<Name>`; it is typed from `BuiltinToolResults` when declared, otherwise `unknown`. The type says a hook answer is validated against the tool's output schema “when it has one,” mapped for the model, and recorded as the tool result. `BuiltinToolResults` is empty in this file (**L1559-1574**), and nothing states a specific `AskUserQuestion` result shape or requires an `answers` value.

```ts
export type ToolCallResult<Name extends string = string> = {
    deny: string;
    result?: undefined;
    context?: undefined;
    ref?: undefined;
    text?: undefined;
    isError?: undefined;
    isReadOnly?: undefined;
    content?: undefined;
    isEnd?: undefined;
} | {
    result: ToolResultOf<Name>;
    content?: readonly ApiContentBlock[];
    isEnd?: boolean;
    context?: readonly string[];
    ref?: number;
    text?: string;
    isReadOnly?: true;
    isError?: undefined;
    deny?: undefined;
} | {
    isError: true;
    result: unknown;
    text?: string;
    ref?: number;
    context?: readonly string[];
    isReadOnly?: true;
    content?: undefined;
    isEnd?: undefined;
    deny?: undefined;
};
```

The first branch's comment (**L20376-20386**) says `{ deny }` refuses and the model receives the text as an error result. The successful branch's comment (**L20388-20407**) says a hook's `result` is its own output and core validates it against the schema if one exists. No tool-specific result constraint is supplied for AskUserQuestion here.

## A hook answer versus the on-screen dialog

**L5648-5650** says `{ deny: reason }` refuses and `{ result }` answers “in place of `next`”; “returning with `next` pending aborts what runs beneath.” So if a hook starts `next(e)` (which proceeds to the built-in call/dialog) and returns its own answer while that promise is pending, the pending downstream call is aborted; the type file does not say the person’s dialog stays open after that early answer.

**L9444-9467** defines `next(e)` as returning `Promise<...>` and `next.signal` as an `AbortSignal` that aborts when the dispatch is abandoned: the user interrupted, a hook above settled first, or this hook ran out of budget. Its comment says anything started by the hook, such as timers or requests, should stop on that signal.

There is no `Promise.race` example in the type file. `$.ui.ask` (**L3165-3179**) is documented as a separate engine dialog; it resolves to the selected label(s) or Other text, and rejects if dismissed or in `-p`. The declarations do not document a pattern that returns an orch/lead answer while keeping the built-in AskUserQuestion dialog open for the person.

## Hook budget

**L7673-7692**: hook budgets count the hook's own time; the clock stops while a `next(e)` or `$` call is in flight (except a `$.clock` wait). On `tool.call`, `tool.check`, `tool.judge`, `tool.run`, and `classic.PreToolUse`, the allowance is 20 minutes. Time while `next(e)`, `$.ui.ask`, `$.tool.call`, `$.agent.call`, `$.agent.spawn`, or `$.mcp.call` is in flight is not counted. Thus minutes spent awaiting a non-API promise in the hook count against its own budget; minutes inside those excluded calls do not. **L7690-7730** gives the `HookBudget` members: `ms: 10_000`, `catchMs: 1_000`, and `lingerMs: 5_000`; the comment for `lingerMs` says it is how long a hook may keep running after `next.signal` aborts, then it is reported as lingering and dispatch has already moved on without it.
