import { hostIdentity } from "../src/hosts/identity.ts";
import { describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { eventAcceptor, formatEventGap, parseEventsOptions, passesStates, renderEvent } from "../src/commands/events.ts";
import { NOTIFY_EVENT } from "../src/protocol/notify.ts";
import { onMonitor } from "../src/notify/monitor.ts";
import { notifySinkLabel } from "../src/notify/format.ts";
import { MONITOR_DEFAULT_ON } from "../src/settings/schema.ts";
import { agentInMineScope, agentInScope } from "../src/policy/scope.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { helpTopic } from "../src/commands/index.ts";
import { subscribeEvents } from "../src/daemon/client/rpc.ts";
import { withinSpaceCeiling } from "../src/shared/space.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { AgentState } from "../src/agent-state.ts";

function transition(oldState: AgentState, newState: Exclude<AgentState, "asking">): NotifyEvent {
  return { host: hostIdentity(), type: "transition", key: "agent", agent: "pi", tab: null, model: null, oldState, newState, ts: "now" };
}

const SUMMARY_CHARS = SETTINGS_DEFAULTS.monitor.summary_chars;

describe("commands/events", () => {
  test("owned renderers and tool help do not expose the retired workspace term", () => {
    const files = ["src/commands/results.ts", "src/commands/events.ts", "src/commands/queue.ts", "src/agent/peers.ts", "src/table.ts"]
      .map((file) => join(import.meta.dir, "..", file));
    const source = files.map((file) => readFileSync(file, "utf8")).join("\\n");
    expect(source).not.toMatch(/description:\s*"[^"]*workspace/i);
    expect(source).not.toContain("spaceName");
    expect(source).not.toContain('host: "local"');
  });

  // Bare `orch events` IS the normal use, so it must need no flags to be useful: a readable
  // line per transition, scoped to the agents this session currently leases. Every flag
  // widens or reshapes that. A default that streamed every session's agents as raw JSON made
  // the caller pass three flags and a jq filter to get back to what it wanted in the first place.
  test("bare events is scoped to this session's agents and renders readable lines", () => expect(parseEventsOptions([])).toEqual({ json: false, sinceSeq: undefined, once: false, scope: "auto", only: null, hide: null, targets: [] }));
  test("parses the scope flags", () => expect(parseEventsOptions(["--all", "--agent", "agent"])).toEqual({ json: false, sinceSeq: undefined, once: false, scope: "any", only: null, hide: null, targets: ["agent"] }));
  test("parses the wake-up flags", () => expect(parseEventsOptions(["--once", "--since-seq", "42", "--json"])).toEqual({ json: true, sinceSeq: 42, once: true, scope: "auto", only: null, hide: null, targets: [] }));
  test("a target is named with --agent, never as a bare word", () => {
    expect(() => parseEventsOptions(["agent"])).toThrow("usage: orch events");
  });
  test("--hide names the states to drop and is never the default", () => {
    expect(parseEventsOptions(["--hide=working,idle"]).hide).toEqual(new Set(["working", "idle"]));
    expect(parseEventsOptions([]).hide).toBeNull();
    const shows = passesStates({ only: null, hide: new Set(["working"]) });
    expect(shows(transition("idle", "working"))).toBe(false);
    expect(shows(transition("working", "done"))).toBe(true);
    expect(passesStates({ only: null, hide: null })(transition("idle", "working"))).toBe(true);
  });
  test("--only keeps just the states it names", () => {
    expect(parseEventsOptions(["--only=done,error"]).only).toEqual(new Set(["done", "error"]));
    const shows = passesStates(parseEventsOptions(["--only=done"]));
    expect(shows(transition("working", "done"))).toBe(true);
    expect(shows(transition("idle", "working"))).toBe(false);
  });
  test("a state list that names nothing is refused", () => {
    expect(() => parseEventsOptions(["--hide=,"])).toThrow("--hide names nothing");
  });

  // `orch monitor` is the orchestrator's watch: the same stream, kept to what it acts on.
  // A mid-turn flip is what flooded the bare events stream, so it never reaches the monitor.
  test("the monitor shows only the monitor.on states and every worker message", () => {
    const shows = onMonitor(MONITOR_DEFAULT_ON);
    expect(shows(transition("working", "done"))).toBe(true);
    expect(shows(transition("working", "error"))).toBe(true);
    expect(shows(transition("working", "blocked"))).toBe(true);
    expect(shows(transition("done", "exited"))).toBe(true);
    expect(shows({ host: hostIdentity(), type: "asking", key: "agent", agent: "pi", tab: null, model: null, oldState: "working", newState: "asking", askCount: 1, gaveUp: false, ts: "now" })).toBe(true);
    expect(shows({ host: hostIdentity(), type: "message", key: "agent", agent: "pi", tab: null, model: null, newState: "message", dispatchId: "d", ts: "now", mail: { id: "m", from: "w", text: "report" } })).toBe(true);
    expect(shows(transition("idle", "working"))).toBe(false);
    expect(shows(transition("working", "idle"))).toBe(false);
    expect(shows(transition("blocked", "working"))).toBe(false);
    expect(shows(transition("working", "waiting"))).toBe(true);
    expect(shows(transition("waiting", "working"))).toBe(true);
    expect(shows({ host: hostIdentity(), type: "closed", key: "agent", agent: "pi", tab: null, model: null, oldState: "done", newState: "closed", ts: "now" })).toBe(false);
    expect(shows({ host: hostIdentity(), type: "task", key: "agent", agent: "pi", tab: null, model: null, oldState: "queued", newState: "claimed", task: "t", ts: "now" })).toBe(false);
  });
  test("the monitor's states come from settings, not from the code", () => {
    const shows = onMonitor(["done"]);
    expect(shows(transition("working", "done"))).toBe(true);
    expect(shows(transition("working", "error"))).toBe(false);
    expect(shows(transition("waiting", "working"))).toBe(false);
  });
  test("the monitor parses the same flags as events under its own usage", () => {
    expect(parseEventsOptions(["--all", "--json"], "monitor")).toEqual({ json: true, sinceSeq: undefined, once: false, scope: "any", only: null, hide: null, targets: [] });
    expect(helpTopic("monitor")).toContain("monitor.on");
  });
  test("includes an adopted agent whose open lease is mine", () => {
    expect(agentInMineScope({ mineAddress: "me", leaseOwner: "me" })).toBe(true);
  });
  test("includes a reused pane leased by me even when another session spawned it", () => {
    const event = { mineAddress: "me", leaseOwner: "me", eventSpawnedBy: "dead-session" };
    expect(agentInMineScope(event)).toBe(true);
  });
  test("includes an unleased agent spawned by this session", () => {
    const event = { mineAddress: "me", leaseOwner: null, recordSpawnedBy: "me" };
    expect(agentInMineScope(event)).toBe(true);
  });
  test("excludes an agent spawned by a different session", () => {
    const event = { mineAddress: "me", leaseOwner: null, recordSpawnedBy: "other" };
    expect(agentInMineScope(event)).toBe(false);
  });
  test("--all passes agents from both sessions", () => {
    const mine = { spaceWide: true, mineAddress: "me", leaseOwner: null, recordSpawnedBy: "me" };
    const other = { spaceWide: true, mineAddress: "me", leaseOwner: "other", recordSpawnedBy: "other" };
    expect(agentInScope(mine)).toBe(true);
    expect(agentInScope(other)).toBe(true);
  });
  test("excludes an agent while another orch holds its lease", () => {
    const event = { mineAddress: "me", leaseOwner: "other", eventSpawnedBy: "me", recordSpawnedBy: "me" };
    expect(agentInMineScope(event)).toBe(false);
  });
  test("describes durable replay and reports pruned history gaps", () => {
    expect(helpTopic("events")).toContain("survives daemon restarts");
    expect(helpTopic("events")).toContain("events retention window");
    expect(formatEventGap(12)).toContain("replay resumes at sequence 12");
  });
  test("names agents by any target form with one repeatable --agent", () => {
    expect(parseEventsOptions(["--agent=api-1", "--agent", "abcagent01"]).targets).toEqual(["api-1", "abcagent01"]);
  });
  test("a subscription with no daemon keeps redialing instead of exiting", () => {
    // One subscription must cover a whole session: a daemon restart drops the
    // socket, and the stream has to come back on its own. Dialing an orch dir with
    // no daemon is the same path a restart takes — it must resolve, not throw.
    const delivered: unknown[] = [];
    const subscription = subscribeEvents(orchDirAt("/nonexistent-orch-dir"), { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, since: 0 }, (event) => delivered.push(event));
    expect(subscription.lastSeq()).toBe(0);
    expect(delivered).toEqual([]);
    subscription.close();
  });
  test("renders opaque plexer coordinates without relabeling them as spaces", () => {
    const event: NotifyEvent = { host: hostIdentity(), type: "transition", key: "agent", space: "wF", agent: "pi", tab: null, model: null, oldState: "working", newState: "done", lastText: "finished", ts: "now" };
    const json = renderEvent(event, true, 4, SUMMARY_CHARS);
    const parsed: unknown = JSON.parse(json);
    expect(parsed).toMatchObject({ space: "wF", streamSeq: 4 });
    expect(parsed).not.toHaveProperty("workspace");
    expect(parsed).not.toHaveProperty("spaceName");
    expect(json).not.toContain("Friendly name");
    const text = renderEvent(event, false, 4, SUMMARY_CHARS);
    expect(text).toContain("[wF]");
    expect(text).not.toContain("Friendly name");

    const absent = renderEvent({ ...event, space: undefined }, true, 5, SUMMARY_CHARS);
    expect(absent).not.toContain("space");
    expect(absent).not.toContain("workspace");
    expect(absent).not.toContain("local");
  });

  // Cost and pack capacity are `orch status` columns. On a stream they made every
  // transition read like a status row and buried what the line exists to say.
  test("a message line is its code, its sender, then the text, and nothing else", () => {
    const mail = "hello orchestrator, this report runs well past the sixty characters a notification title keeps";
    const line = renderEvent({ host: hostIdentity(), type: "message", key: "agent", space: "wF", agent: "pi", tab: null, model: null, newState: "message", dispatchId: "dispatch-message", ts: "now", mail: { id: "mail-1", from: "worker", text: mail } }, false, 4, SUMMARY_CHARS);
    expect(line).toBe(`MESSAGE mail from worker: ${mail}`);
  });

  test("a message with no sender drops the from", () => {
    const line = renderEvent({ host: hostIdentity(), type: "message", key: "agent", agent: "pi", tab: null, model: null, newState: "message", dispatchId: "d", ts: "now", mail: { id: "42447aaf-13cb", from: null, text: "go" } }, false, 4, SUMMARY_CHARS);
    expect(line).toBe("MESSAGE 42447aaf: go");
  });

  test("a message past monitor.summary_chars keeps its start in view and ends cut", () => {
    const mail = "long status ".repeat(SUMMARY_CHARS);
    const line = renderEvent({ host: hostIdentity(), type: "message", key: "agent", agent: "pi", tab: null, model: null, newState: "message", dispatchId: "d", ts: "now", mail: { id: "42447aaf-13cb-4b69-becc-0cbbad272bc8", from: "claude-h16tjo02", text: mail } }, false, 4, SUMMARY_CHARS);
    expect(line).toStartWith("MESSAGE 42447aaf from claude-h16tjo02: long status");
    expect(line).toEndWith("...");
    expect(line.length).toBe("MESSAGE 42447aaf from claude-h16tjo02: ".length + SUMMARY_CHARS);
  });

  // A worker's report is the line's point: a monitor cut at a notification's title width
  // read "0 passed, 7 failed beca" and sent the orchestrator to the diff to learn why.
  test("a done line keeps the report up to monitor.summary_chars, then marks the cut", () => {
    const report = `pending: src/a.ts, src/b.ts. 0 passed, 7 failed because src/c.ts from another task does not compile yet. ${"x".repeat(SUMMARY_CHARS)}`;
    const event: NotifyEvent = { host: hostIdentity(), type: "transition", key: "agent", space: "wF", agent: "pi", tab: null, model: null, oldState: "working", newState: "done", lastText: report, ts: "now" };
    const line = renderEvent(event, false, 4, SUMMARY_CHARS);
    expect(line).toContain("7 failed because src/c.ts from another task does not compile yet.");
    expect(line).toContain(`${report.slice(0, SUMMARY_CHARS - 3)}...`);
    expect(line).not.toContain(report.slice(0, SUMMARY_CHARS - 2));
  });

  test("an agent in no space gets no empty bracket on its line", () => {
    const event: NotifyEvent = { host: hostIdentity(), type: "transition", key: "agent", agent: "pi", tab: null, model: null, oldState: "working", newState: "done", ts: "now" };
    expect(renderEvent(event, false, 4, SUMMARY_CHARS)).not.toContain("[]");
    expect(renderEvent({ ...event, space: "" }, false, 4, SUMMARY_CHARS)).not.toContain("[]");
  });

  test("an event line says what happened, never the fleet's books", () => {
    const event: NotifyEvent = { host: hostIdentity(), type: "transition", key: "agent", space: "wF", agent: "pi", tab: null, model: null, oldState: "working", newState: "done", ts: "now" };
    const line = renderEvent(event, false, 4, SUMMARY_CHARS);
    expect(line).toEndWith("working→done");
    expect(line).not.toContain("pack");
    expect(line).not.toContain("$");
  });

  test("rejects malformed event and labels sinks", () => {
    expect(NOTIFY_EVENT.safeParse({ host: hostIdentity(), type: "transition", key: "k", agent: null, tab: null, model: null, oldState: "idle", newState: "done", ts: "now" }).success).toBe(true);
    // Every event names the host its agent runs on; one without a host is malformed.
    expect(NOTIFY_EVENT.safeParse({ type: "transition", key: "k", agent: null, tab: null, model: null, oldState: "idle", newState: "done", ts: "now" }).success).toBe(false);
    expect(NOTIFY_EVENT.safeParse({ key: "k" }).success).toBe(false);
    expect(notifySinkLabel({ id: "command", command: ["echo", "ok"] })).toBe("command echo ok");
  });
});

describe("commands/events space ceiling", () => {
  test("matches an event's stamped space and lets an unplaced caller hear all", () => {
    expect(withinSpaceCeiling("w1", "w1")).toBe(true);
    expect(withinSpaceCeiling("w1", "w2")).toBe(false);
    expect(withinSpaceCeiling("w1", null)).toBe(true);
  });

  test("a session hears its workers and its mail, never its own transitions", () => {
    const me = mintAgentId();
    const worker = mintAgentId();
    const accepts = eventAcceptor({ ...parseEventsOptions([]), targets: ["recon"] }, new Set([worker]), { mine: true, address: me }, "w1");
    expect(accepts({ ...transition("working", "done"), key: worker, space: "w1", spawnedBy: me })).toBe(true);
    expect(accepts({ host: hostIdentity(), type: "message", key: me, agent: "orchestrator", tab: null, model: null, newState: "message", dispatchId: "d", ts: "now", mail: { id: "m", from: "w", text: "report" } })).toBe(true);
    expect(accepts({ ...transition("working", "done"), key: me, space: "w1", spawnedBy: me })).toBe(false);
    expect(accepts({ ...transition("working", "done"), key: me, space: "w1", spawnedBy: me })).toBe(false);
  });
});

