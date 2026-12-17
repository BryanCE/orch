/**
 * Codex `notify` program shim for orch presence.
 *
 * Bundled by `bun run build:notify` into dist/scripts/codex-notify.js as plain
 * node-compatible ESM. Codex spawns its configured `notify` program with a
 * single JSON string argument describing the event (fire-and-forget, no
 * stdin/stdout read back) — the shim runs under WHATEVER runtime the user has
 * (node, deno, or bun; `codexAdapter.installShim()` probes their PATH), never
 * assumes one. Usage: `<runtime> <shim> <json>` (argv[2] is the JSON string).
 * Identity parsing stays in its one boundary module (src/shared/agent-id.ts);
 * the notify wire vocabulary stays in its one leaf module
 * (./events.ts, which orchd's codex adapter imports too — the adapter proper is
 * setup-time code this shim must not carry); presence reports
 * go through the daemon socket.
 */
import { detectCodexState, extractCodexResult } from "./events.ts";
import { presenceSession } from "orch/core/daemon/client/report-session.ts";
import { machineFromProcess } from "orch/core/machine.ts";
import { reportOnce } from "orch/core/daemon/client/socket.ts";
import { projectRoot } from "orch/core/util.ts";
import { textValue, truncateOptional } from "orch/core/text.ts";
import type { StatusPatch } from "orch/core/protocol/shapes/reports.ts";

const machine = machineFromProcess();
const session = presenceSession(machine.getenv);
if (session.kind === "not-orch") process.exit(0);

const raw = process.argv[2];

// Every codex notify event today is `agent-turn-complete`, fired only after a
// settled successful turn (design D1) — synthesizing exitCode: 0 here (never
// inside detectState itself) is what makes that resolve to "done" rather than
// the "idle" a bare completion record would otherwise produce.
const state = detectCodexState({ output: raw, exitCode: 0 });
const resultText = extractCodexResult({ output: raw });
// The headless backend mirrors the log path it recorded at spawn (D3a) into
// this env var so the notify report can stamp the same sessionPath the backend
// registry knows about, without ever scanning a directory for it.
const sessionPath = textValue(machine.getenv("ORCH_AGENT_LOG"));
const finishedAt = machine.now();
const patch: StatusPatch = {
  state,
  lastText: truncateOptional(resultText, session.settings.daemon.report_text_chars) ?? undefined,
  sessionPath: sessionPath ?? undefined,
  project: projectRoot(machine.getenv),
  finishedAt,
};

await reportOnce(session.orchDir, "report-status", { key: session.key, status: { ...patch, filesTouched: patch.filesTouched == null ? patch.filesTouched : [...patch.filesTouched] } }, session.settings.daemon.report_timeout_ms);
if (resultText !== undefined) {
  await reportOnce(session.orchDir, "report-result", {
    key: session.key,
    result: { text: resultText, sessionPath, finishedAt },
  }, session.settings.daemon.report_timeout_ms);
}
