// The host-facing surface of the bridge for this agent's own run: `orch_ask`, the
// tool gate, every host lifecycle event handler that keeps
// presence in sync, and the host-event payload guards those handlers consume. The
// peer-facing commands and tools are registered by peers.ts.
//
// All presence I/O goes through the injected AgentPresence binding and all
// notification delivery through the injected notifier, so this module is
// backend-agnostic.
import { Type } from "typebox";
import { isThinkingLevel } from "../policy/thinking.ts";
import { readOnlyRefusal } from "../policy/read-only.ts";
import { term } from "../policy/vocabulary.ts";
import { errorMessage } from "../util.ts";
import type { SettingsManager } from "../types/services.ts";
import { NO_RULING } from "../policy/tool-gate-text.ts";
import { registerPeerTools, toolResult } from "./peers.ts";
import { extractText, isAssistantMessageLike, LAST_TEXT_MAX } from "./presence.ts";
import { sessionUsageCost } from "../shared/session-usage.ts";
import { isRecord, isUnknownArray, optionalString } from "../util.ts";
import { truncate } from "../text.ts";
import { prepareWorkerTask } from "../worker-prompt.ts";
import type { AgentToolsOptions, AssistantMessageLike, BridgeToolResult, HarnessApi, HarnessContext } from "../types/agent.ts";
import type { BridgeNotification } from "../protocol/shapes/reports.ts";
import { MS_PER_SECOND } from "../units.ts";
import { isJsonValue } from "../protocol/shapes/json.ts";

/** Radix for base-36 random identifiers. */
const RADIX_BASE36 = 36;

interface ModelSelectEventLike {
  model: unknown;
}

interface ThinkingLevelSelectEventLike {
  level: unknown;
}

interface BeforeAgentStartEventLike {
  prompt: unknown;
}

interface MessageEndEventLike {
  message: unknown;
}

interface AgentEndEventLike {
  messages: unknown;
}

interface ToolExecutionStartEventLike {
  toolCallId?: unknown;
  toolName: unknown;
  args: unknown;
}

interface OrchAskParams {
  question: string;
}

function isModelSelectEvent(value: unknown): value is ModelSelectEventLike {
  return isRecord(value) && "model" in value;
}

function isThinkingLevelSelectEvent(value: unknown): value is ThinkingLevelSelectEventLike {
  return isRecord(value) && "level" in value;
}

function isBeforeAgentStartEvent(value: unknown): value is BeforeAgentStartEventLike {
  return isRecord(value) && "prompt" in value;
}

function isMessageEndEvent(value: unknown): value is MessageEndEventLike {
  return isRecord(value) && "message" in value;
}

function isAgentEndEvent(value: unknown): value is AgentEndEventLike {
  return isRecord(value) && "messages" in value;
}

function isToolExecutionStartEvent(value: unknown): value is ToolExecutionStartEventLike {
  return isRecord(value) && "toolName" in value && "args" in value;
}

interface ToolCallEventLike {
  toolName: string;
  input: unknown;
}

function isToolCallEvent(value: unknown): value is ToolCallEventLike {
  return isRecord(value) && typeof value.toolName === "string" && "input" in value;
}

function noOrchestratorAnswer(): BridgeToolResult {
  return toolResult(`no answer from ${term("orch")} (timeout) - proceed with your best judgment and note the open question in your final reply.`);
}

/**
 * Registers this agent's own tools and lifecycle handlers, and delegates the
 * peer-facing surface to peers.ts.
 *
 * Returns the blocked-signal handler the composition root relays the plexer's
 * out-of-band blocked events into — the event channel itself is backend
 * vocabulary and never named here.
 */
export function registerAgentTools(
  harness: HarnessApi,
  options: AgentToolsOptions,
  settings: SettingsManager,
): {
  onBlockedChange: (active: boolean, label: string | undefined) => void;
} {
  const { presence, daemon, notify, refreshLabels } = options;
  const { state, blocked, text: runText } = presence;

  let askingPreviousState: typeof state.state | undefined;
  let blockedNotified = false;

  // A worker talks to its spawner through its reply and orch_ask; the peer tools are a lead's, unless the settings give them to workers.
  if (!options.worker || settings.current().fleet.worker_peer_tools) registerPeerTools(harness, presence, daemon);

  harness.registerTool({
    name: "orch_ask",
    label: `Ask ${term("orch")}`,
    description: `Ask the ${term("orch")} a blocking question and wait for its answer.`,
    promptSnippet: `Ask the ${term("orch")} a blocking decision question and wait for its answer`,
    promptGuidelines: [`Use orch_ask when blocked on a decision the ${term("orch")} must make (ambiguous spec, missing file, risky choice) - it blocks until the ${term("orch")} answers; do not use it for things you can verify yourself.`],
    parameters: Type.Object({
      question: Type.String({ description: `Decision question for the ${term("orch")}` }),
    }),
    async execute(_toolCallId, params: OrchAskParams, signal, _onUpdate, ctx: HarnessContext) {
      try {
        const agentId = presence.ownPresenceKey(ctx);
        if (!agentId) return noOrchestratorAnswer();
        const id = Math.random().toString(RADIX_BASE36).slice(2, 10);
        const askedAt = Date.now();
        const ts = new Date(askedAt).toISOString();
        const question = truncate(params.question, 200);
        await daemon.postQuestion({ notice: "question", agentId, questionId: id, question, askedAt, options: [] });
        askingPreviousState = state.state;
        state.asking = { question, id, ts };
        state.state = "asking";
        presence.writeStatus();
        const notificationEvent: BridgeNotification = {
          key: state.key,
          space: undefined,
          agent: state.label ?? state.agent,
          tab: state.tabLabel,
          model: state.model ? `${state.model.id}:${state.thinking ?? ""}`.replace(/:$/, "") : null,
          oldState: askingPreviousState ?? "working",
          newState: "asking",
          task: `Q: ${params.question}`,
          ts,
        };
        notify(notificationEvent);

        const reNotifyTimer = setInterval(() => {
          notify(notificationEvent);
        }, 60 * MS_PER_SECOND);
        try {
          const answer = await presence.answers.await(id, signal);
          return toolResult(answer.text);
        } catch {
          return noOrchestratorAnswer();
        } finally {
          clearInterval(reNotifyTimer);
        }
      } catch {
        return noOrchestratorAnswer();
      } finally {
        state.asking = undefined;
        if (askingPreviousState) state.state = askingPreviousState;
        askingPreviousState = undefined;
        presence.writeStatus();
      }
    },
  });

  // ---- lifecycle ----
  harness.on("session_start", (_event, ctx: HarnessContext) => {
    presence.setLastCtx(ctx);
    presence.initPresence(ctx);
    presence.updateSessionRef(ctx);
    presence.updateModel(ctx);
    presence.writeStatus();
    presence.modelControl.onSessionStart();
    void refreshLabels().catch(() => {
      /* noop */
    });
  });

  harness.on("model_select", (event: unknown) => {
    if (isModelSelectEvent(event) && isRecord(event.model)) {
      const provider = optionalString(event.model.provider);
      const id = optionalString(event.model.id);
      if (provider && id) {
        state.model = { provider, id };
        presence.modelControl.onModelSelect(state.model);
      }
    }
    presence.writeStatus();
  });

  harness.on("thinking_level_select", (event: unknown) => {
    if (isThinkingLevelSelectEvent(event) && isThinkingLevel(event.level)) {
      state.thinking = event.level;
      presence.modelControl.onThinkingLevelSelect(event.level);
    }
    presence.writeStatus();
  });

  harness.on("before_agent_start", (event: unknown, ctx: HarnessContext) => {
    presence.setLastCtx(ctx);
    if (isBeforeAgentStartEvent(event) && typeof event.prompt === "string" && event.prompt.trim()) {
      state.task = prepareWorkerTask(event.prompt);
      state.dispatchId = presence.dispatchIdFor(event.prompt);
    }
  });

  harness.on("agent_start", (_event, ctx: HarnessContext) => {
    presence.setLastCtx(ctx);
    presence.initPresence(ctx);
    state.state = "working";
    state.startedAt = Date.now();
    state.finishedAt = undefined;
    state.currentFile = undefined;
    state.filesTouched = [];
    state.lastError = undefined;
    runText.runFull = undefined;
    presence.updateSessionRef(ctx);
    presence.updateModel(ctx);
    presence.writeStatus();
    void refreshLabels().catch(() => {
      /* noop */
    });
  });

  harness.on("turn_end", (_event, ctx: HarnessContext) => {
    presence.setLastCtx(ctx);
    state.turns += 1;
    presence.updateContextUsage(ctx);
    presence.writeStatus();
  });

  harness.on("message_end", (event: unknown, ctx: HarnessContext) => {
    presence.setLastCtx(ctx);
    if (!isMessageEndEvent(event) || !isAssistantMessageLike(event.message)) return;
    const message = event.message;
    const text = extractText(message.content);
    if (text.trim()) {
      runText.lastFull = text;
      runText.runFull = text;
      state.lastText = truncate(text, LAST_TEXT_MAX);
    }
    const usage = message.usage;
    if (usage) {
      state.tokens.input += usage.input ?? 0;
      state.tokens.output += usage.output ?? 0;
      state.tokens.cacheRead += usage.cacheRead ?? 0;
      state.tokens.cacheWrite += usage.cacheWrite ?? 0;
      state.cost += sessionUsageCost(usage);
    }
    presence.writeStatus();
  });

  function currentFileCandidate(args: unknown): string | undefined {
    if (!isRecord(args)) return undefined;
    const candidate = args.path ?? args.file_path ?? args.filePath;
    return typeof candidate === "string" ? candidate : undefined;
  }

  const WRITING_TOOLS = new Set(["edit", "write", "multi_edit", "apply_patch"]);

  function recordFileTouched(toolName: string, file: string | undefined): void {
    if (!file || !WRITING_TOOLS.has(toolName)) return;
    if (!state.filesTouched.includes(file)) state.filesTouched.push(file);
  }

  function shouldWriteToolStatus(
    previousTool: string | undefined,
    currentTool: string | undefined,
    file: string | undefined,
  ): boolean {
    return currentTool !== previousTool || !!file;
  }

  function recordToolStart(event: unknown): void {
    if (!isToolExecutionStartEvent(event)) return;
    const name = typeof event.toolName === "string" ? event.toolName : "";
    const previousTool = state.lastTool;
    if (name) state.lastTool = name;
    const file = currentFileCandidate(event.args);
    if (file && file !== state.currentFile) {
      state.currentFile = file;
    }
    recordFileTouched(name, file);
    if (shouldWriteToolStatus(previousTool, state.lastTool, file)) {
      presence.writeStatus();
    }
  }

  harness.on("tool_execution_start", recordToolStart);

  // tool_call is the one hook that can still stop or change a call before it runs. A read-only
  // agent is refused every call that is not a read, or a write inside its output directory. Every
  // shell call of a session orchd knows asks orchd's gate, which rules on each restriction list.
  harness.on("tool_call", async (event: unknown) => {
    if (!isToolCallEvent(event)) return undefined;
    if (options.readOnly !== null) {
      const refusal = readOnlyRefusal(options.readOnly, event.toolName, event.input);
      if (refusal !== undefined) return { block: true, reason: refusal };
    }
    if (state.key === "" || !options.identity.tools.shells.includes(event.toolName)) return undefined;
    if (!isRecord(event.input) || typeof event.input.command !== "string") return undefined;
    if (!isJsonValue(event.input)) return { block: true, reason: NO_RULING };
    const ruling = await daemon.ask("tool-gate", { key: state.key, cwd: process.cwd(), tool: event.toolName, input: event.input, command: event.input.command, env: {} });
    if (ruling === undefined) return { block: true, reason: NO_RULING };
    if (ruling.ruling === "refuse") return { block: true, reason: ruling.reason };
    if (ruling.ruling === "run") return undefined;
    event.input.command = ruling.command;
    // The host's shell timeout is in seconds and absent means none; the lock wait must not eat it.
    if (typeof event.input.timeout === "number") event.input.timeout += Math.ceil(ruling.lockWaitMs / MS_PER_SECOND);
    return undefined;
  });

  function finalFailedAssistantMessage(messages: readonly unknown[]): AssistantMessageLike | undefined {
    for (let i = messages.length - 1; i >= 0; i--) {
      const message = messages[i];
      if (!isAssistantMessageLike(message)) continue;
      if (message.stopReason !== "error" && message.stopReason !== "aborted") return undefined;
      return message;
    }
    return undefined;
  }

  function failedAssistantError(message: AssistantMessageLike): string {
    if (typeof message.errorMessage === "string" && message.errorMessage.trim()) {
      return message.errorMessage;
    }
    return message.stopReason === "aborted" ? "aborted" : "error";
  }

  function recordFailedAgentRun(message: AssistantMessageLike, ctx: HarnessContext): void {
    const stopReason = message.stopReason === "aborted" ? "aborted" : "error";
    const errorText = failedAssistantError(message);
    const partial = extractText(message.content);
    state.state = stopReason === "aborted" ? "aborted" : "error";
    state.lastError = errorText;
    state.finishedAt = Date.now();
    presence.updateContextUsage(ctx);
    const text = partial.trim()
      ? `${partial.trim()}\n\n[${stopReason}] ${errorText}`
      : `[${stopReason}] ${errorText}`;
    runText.lastFull = text;
    runText.runFull = text;
    state.lastText = truncate(text, LAST_TEXT_MAX);
    presence.writeResult(text);
    presence.writeStatus();
  }

  // agent_end carries every message from the run. Failures/aborts land as the
  // last assistant message with stopReason "error" | "aborted" + errorMessage
  // (see the harness's AssistantMessage type). No turn_error event exists.
  function recordAgentEnd(event: unknown, ctx: HarnessContext): void {
    presence.setLastCtx(ctx);
    if (!isAgentEndEvent(event) || !isUnknownArray(event.messages)) return;
    const message = finalFailedAssistantMessage(event.messages);
    if (message) recordFailedAgentRun(message, ctx);
  }

  harness.on("agent_end", recordAgentEnd);

  function completeSettledAgentRun(ctx: HarnessContext | undefined): void {
    // A settled turn is terminal even when its assistant content is empty (for
    // example a tool-only turn). Keep the existing done/idle vocabulary while
    // ensuring neither shape can remain working; result extraction separately
    // falls back to the last assistant text in the native session file.
    const finalText = runText.runFull;
    state.state = finalText ? "done" : "idle";
    state.finishedAt = Date.now();
    try {
      if (ctx) presence.updateContextUsage(ctx);
      if (finalText) presence.writeResult(finalText);
    } catch (error: unknown) {
      // A failing end-hook operation must not strand the agent as working. Keep
      // the terminal state and retain a useful error for the daemon/event row.
      state.lastError = errorMessage(error);
      state.state = "error";
    } finally {
      // writeStatus is itself best-effort, but always gets one terminal attempt
      // in the same callback tick, including empty/error-shaped settle events.
      presence.writeStatus();
    }
  }

  // The settle signal fires only when the run will not auto-continue (no retry
  // or compaction continuation pending) — the real "done", unlike agent_end.
  function settleAgentRun(_event: unknown, ctx?: HarnessContext): void {
    if (ctx) presence.setLastCtx(ctx);
    // agent_end already recorded an error/abort for this run — do not clobber it
    // with a synthetic done from a previous successful run. Refresh
    // context when available, but still publish the existing terminal status.
    if (state.state === "error" || state.state === "aborted") {
      try { if (ctx) presence.updateContextUsage(ctx); } finally { presence.writeStatus(); }
      return;
    }
    completeSettledAgentRun(ctx);
  }

  harness.on(options.identity.settleEvent, settleAgentRun);

  function onBlockedChange(active: boolean, label: string | undefined): void {
    if (active) {
      if (blocked.count === 0 && !blockedNotified) {
        const notificationSummary = label ?? "";
        notify({
          key: state.key,
          space: undefined,
          agent: state.label ?? state.agent,
          tab: state.tabLabel,
          model: state.model ? `${state.model.id}:${state.thinking ?? ""}`.replace(/:$/, "") : null,
          oldState: state.state,
          newState: "blocked",
          task: notificationSummary,
          ts: new Date().toISOString(),
        });
        blockedNotified = true;
      }
      blocked.count += 1;
      blocked.message = label;
    } else {
      blocked.count = Math.max(0, blocked.count - 1);
      if (blocked.count === 0) {
        blocked.message = undefined;
        blockedNotified = false;
      }
    }
    presence.writeStatus();
  }

  harness.on("session_shutdown", () => {
    presence.stopPresence();
    // Not `exited`: a session shutdown is also what `/new` fires, and the
    // process is still here. Exit is the daemon's finding from the recorded
    // process (Rule 11), never a claim the agent writes about itself.
    presence.writeStatus();
  });

  return { onBlockedChange };
}
