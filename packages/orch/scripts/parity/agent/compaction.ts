#!/usr/bin/env bun
/** Records compaction registration and turn-end requests against a fake harness. */
import { PI_IDENTITY } from "../../../extensions/pi/vocabulary.ts";
import { registerCompaction } from "../../../src/agent/compaction.ts";
import type { HarnessApi, HarnessContext, HarnessEventHandler } from "../../../src/types/agent.ts";
import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

function run(tokens: number, point: number, complete: boolean): number {
  const handlers: HarnessEventHandler[] = [];
  let requests = 0;
  const harness: HarnessApi = {
    on: (event, handler) => { if (event === "turn_end") handlers.push(handler); },
    registerTool: () => undefined,
    registerCommand: () => undefined,
    sendUserMessage: () => undefined,
    setModel: () => Promise.resolve(true),
    getThinkingLevel: () => undefined,
    setThinkingLevel: () => undefined,
    events: { on: () => undefined },
  };
  const ctx: HarnessContext = {
    hasUI: false,
    model: { provider: "p", id: "m" },
    sessionManager: { getSessionFile: () => undefined, getSessionId: () => undefined, getBranch: () => [] },
    modelRegistry: { find: () => undefined },
    ui: { notify: () => undefined, setStatus: () => undefined, setWidget: () => undefined },
    isIdle: () => true,
    getContextUsage: () => ({ tokens }),
    compact: (options) => { requests += 1; if (complete) options.onComplete?.(); },
  };
  const settings = testServices({
    orchDir: orchDirAt("/work/project"),
    settings: { workers: { compact_at_tokens: { pi: { "p/m": point } } } },
  }).settings;
  registerCompaction(harness, PI_IDENTITY, settings);
  for (const handler of handlers) void handler({}, ctx);
  for (const handler of handlers) void handler({}, ctx);
  return requests;
}

printCalls([
  call("registerCompaction", run, 99, 100, false),
  call("registerCompaction", run, 100, 100, false),
  call("registerCompaction", run, 100, 100, true),
]);
