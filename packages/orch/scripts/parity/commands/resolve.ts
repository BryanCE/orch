import { call, printCalls } from "../calls.ts";
import { placeLabel, refuseForeignHolder, targetName } from "../../../src/commands/resolve.ts";
import type { CallerSelf } from "../../../src/commands/self.ts";

function callerSelf(kind: CallerSelf["kind"]): CallerSelf {
  return { id: null, kind, space: null, view: null, depth: 0, stored: null };
}

const calls = [
  call("targetName", targetName, { view: { name: "view-name" }, entity: { name: "entity-name", key: "agent-key" } }),
  call("targetName", targetName, { view: null, entity: { name: "entity-name", key: "agent-key" } }),
  call("targetName", targetName, { entity: { name: null, key: "agent-key" } }),
  call("targetName", targetName, { view: { name: "模型" }, entity: { name: null, key: "agent-key" } }),
  call("placeLabel", placeLabel, { place: { kind: "here", plexer: null, handle: "%7" }, key: "agent-key" }),
  call("placeLabel", placeLabel, { place: { kind: "host", host: "remote" }, key: "remote-key" }),
  call("placeLabel", placeLabel, { place: { kind: "here", plexer: null, handle: "模型-pane" }, key: "agent-key" }),
  call("placeLabel", placeLabel, { place: { kind: "host", host: "hôte" }, key: "key-非ASCII" }),
  call("refuseForeignHolder", refuseForeignHolder, callerSelf("operator"), "agent", { holder: null, callerOwns: false }),
  call("refuseForeignHolder", refuseForeignHolder, callerSelf("agent"), "agent", { holder: "other", callerOwns: false }),
  call("refuseForeignHolder", refuseForeignHolder, callerSelf("agent"), "agent", { holder: "self", callerOwns: true }),
  call("refuseForeignHolder", refuseForeignHolder, callerSelf("operator"), "agent", { holder: "other", callerOwns: false }, true),
  call("refuseForeignHolder", refuseForeignHolder, callerSelf("session"), "模型", { holder: null, callerOwns: false }, true),
];

printCalls(calls);
