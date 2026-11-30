# W3: pure text module, and tests for the prompt report

All paths are inside `packages/orch/`. Another task rewrites `src/adapters/claude.ts` and
every file in `extensions/claude/` at the same time. Do not edit them. A check error that
names only those files is another task's: report `pending`.

## T1 Move the pure text helpers out of `src/util.ts`
Cause: `src/util.ts` imports `node:fs`, and a module that imports a pure helper from it
cannot go into a bundle that has no Node API.
Create `src/text.ts`. Its first line is the comment
`// Text atoms with no I/O. A harness mod bundles this module, so it imports nothing.`
Move into it, word for word and with their comments, from `src/util.ts`: `textValue`, the
constant `ELLIPSIS` with its comment (not exported), the comment block that starts
"Shorten `text` to at most `max` characters", `truncate`, and `truncateOptional`. Put the
"Shorten" comment block directly above `truncate`. `countOf` stays in `src/util.ts`.
Delete the moved code from `src/util.ts`. If `src/util.ts` uses one of the three functions,
import it there from `./text.ts`. Add no re-export.
Fix every importer: in each file that imports `textValue`, `truncate` or `truncateOptional`
from `util.ts`, import those names from `text.ts` (same relative depth as its `util.ts`
import; `orch/core/text.ts` where the file imports `orch/core/util.ts`) and keep its other
`util.ts` names where they are. Search `src`, `extensions`, `test`, `scripts`, `bin` and
`../web/src`.
Edit `src/shared/transcript.ts`: L4 becomes two lines,
`import { isRecord } from "../json.ts";` and `import { textValue } from "../text.ts";`.
Edit `src/shared/bridge-message.ts`: L1 becomes `import { isRecord } from "../json.ts";`.
Skip `src/adapters/claude.ts` and `extensions/claude/`: list each import line you skipped
there as `path:line` in your report message.
Verify: src/text.ts src/util.ts src/shared/transcript.ts src/shared/bridge-message.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Tests for the prompt report and the typed path
The new signatures you build against, both in `src/daemon/server/status-report.ts`:
```ts
export function openLaunchRun(orchDir: OrchDir, key: string, prompt: string, now = Date.now()): void
export function acceptPromptReport(orchDir: OrchDir, key: string, prompt: string, delivery: { id: string; action: "dispatch" | "steer" | "answer" } | null, publish: (event: NotifyEvent) => void, now = Date.now()): { ok: true }
```
`src/control/echo.ts` is deleted. `ControlAck` is `"expected" | "none"`.
Edit `test/daemon-events.test.ts`:
- L194 becomes `openLaunchRun(orchDir, key, "reply ok");`.
- The test "a harness that echoes its launch prompt binds the echo to the launch's run": its
  title becomes "a prompt no delivery carried starts the launch run still waiting". Its two
  changed lines become `openLaunchRun(orchDir, key, "reply ok");` and
  `acceptPromptReport(orchDir, key, "reply ok", null, () => { /* working */ });`. After the
  line that reads `dispatchId`, add `expect(dispatchId).toBeString();`.
- Replace the whole test "a prompt report acks the typed dispatch and binds the run to it" with:
  ```ts
  test("a prompt report binds the run to the dispatch that carried it", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    report(orchDir, key, { state: "idle" }, () => { /* start */ });
    const events: NotifyEvent[] = [];
    acceptPromptReport(orchDir, key, "do   the\ntask", { id: "d-carried", action: "dispatch" }, (event) => { events.push(event); });
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-carried", task: "do   the\ntask" });
    expect(events.map(eventState)).toEqual(["working"]);
  });

  test("a steer or an answer keeps the run it lands in", () => {
    const orchDir = tempOrchDir();
    const key = mintAgentId();
    seedAgent(orchDir, key);
    report(orchDir, key, { state: "asking", dispatchId: "d-run", task: "work", startedAt: 1 }, () => { /* seed */ });
    acceptPromptReport(orchDir, key, "also do this", { id: "d-steer", action: "steer" }, () => { /* steer */ });
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-run", task: "work" });
    acceptPromptReport(orchDir, key, "yes", { id: "d-answer", action: "answer" }, () => { /* answer */ });
    expect(selectAgentStatus(orchDir, key)).toMatchObject({ state: "working", dispatchId: "d-run", task: "work" });
  });
  ```
- Delete the whole test "the task is the text orchd typed, not the wrapper a harness echoes it in".
- In "a result report with no dispatch id settles the run its status row holds": delete the
  `expectEcho` line, and the report line becomes
  `acceptPromptReport(orchDir, key, "work", { id: "d-bound", action: "dispatch" }, () => { /* start */ });`.
- The test "a prompt orch never typed opens a run that is no dispatch of orch's": its title
  becomes "a prompt no delivery carried opens a run that is no dispatch of orch's, once the
  last run started", and its report line becomes
  `acceptPromptReport(orchDir, key, "typed by the human", null, () => { /* start */ });`.
- Delete each import that is now unused (`echo.ts`, and `confirmDelivery`, `piAdapter`,
  `claudeAdapter` when nothing else uses them).
Edit `test/control-dispatch.test.ts`:
- Delete the L15 import of `echo.ts`.
- In "uses the backend input path when the adapter bridge takes no steers": the harness
  becomes one with no bridge. `seedAgent(key, { adapter: "codex", ... })` and
  `seedStatus(directory, key, { agent: "codex" })`. Delete the comment at L327 and the
  `echoAwaited` line. The outcome line becomes
  `expect(outcome).toEqual({ outcome: "invoke", ack: "none" });`. Delete `forgetEchoes(key);`.
Run the two test files once, after the edits. For each test that fails, report its title and
its error in your report message, and change nothing more.
Verify: test/daemon-events.test.ts test/control-dispatch.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
