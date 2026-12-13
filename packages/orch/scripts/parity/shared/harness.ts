import { buildHeadlessArgv, buildInteractiveArgv, echoesPrompts, isAdapterId, isLifecycleVerb, NO_COMPACTION, NO_EXTENSION, launchCompaction } from "../../../src/shared/harness.ts";
import { call, printCalls } from "../calls.ts";
printCalls([
  call("noCompaction", () => NO_COMPACTION),
  call("noExtension", () => NO_EXTENSION),
  call("launchCompaction", () => launchCompaction((tokens) => ({ env: { LIMIT: String(tokens) }, args: [] }), ["LIMIT"]).launch({ model: 123 }, "model")),
  call("buildInteractiveArgv", buildInteractiveArgv, "agent", { model: "m" }),
  call("buildInteractiveArgv", buildInteractiveArgv, "agent", {}),
  call("buildHeadlessArgv", buildHeadlessArgv, "agent", ["--quiet"], { model: "m" }, "prompt"),
  call("buildHeadlessArgv", buildHeadlessArgv, "agent", [], {}, "prompt"),
  ...["pi", "bad"].map((value) => call("isAdapterId", isAdapterId, value)),
  ...["reset", "bad"].map((value) => call("isLifecycleVerb", isLifecycleVerb, value)),
  call("echoesPrompts", echoesPrompts, { id: "x", bridge: null, supported: null, hooks: { reports: ["prompt"] } }),
  call("echoesPrompts", echoesPrompts, { id: "x", bridge: null, supported: null, hooks: null }),
]);
