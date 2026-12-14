import { call, printCalls } from "../../calls.ts";
import { OrcaBackend } from "../../../../src/backends/orca/index.ts";
import type { OrcaExecutor } from "../../../../src/backends/orca/cli.ts";

const terminals = {
  terminals: [
    { handle: "h1", ptyId: null, worktreeId: "w1", worktreePath: "/work", branch: "main", tabId: "t1", leafId: "l1", title: "one", connected: true, writable: true, lastOutputAt: null },
    { handle: "h2", ptyId: null, worktreeId: "w1", worktreePath: "/work", branch: "main", tabId: "t1", leafId: "l2", title: null, connected: true, writable: true, lastOutputAt: null },
  ],
};

function fixture(answers: Readonly<Record<string, unknown>> = {}): { backend: OrcaBackend; calls: string[][] } {
  const calls: string[][] = [];
  const executor: OrcaExecutor = (_command, args) => {
    const command = args.at(-1) === "--json" ? args.slice(0, -1) : args;
    calls.push([...args]);
    const key = command.join(" ");
    if (key === "terminal list") return JSON.stringify({ id: "r", ok: true, result: answers[key] ?? terminals });
    const answer = answers[key];
    if (answer !== undefined) return JSON.stringify({ id: "r", ok: true, result: answer });
    return JSON.stringify({ id: "r", ok: true, result: null });
  };
  return { backend: new OrcaBackend({ executor }), calls };
}

function record(body: (backend: OrcaBackend) => unknown, answers: Readonly<Record<string, unknown>> = {}): { value: unknown; calls: string[][] } {
  const { backend, calls } = fixture(answers);
  try {
    return { value: body(backend), calls };
  } catch (error) {
    return { value: { error: error instanceof Error ? error.message : String(error) }, calls };
  }
}

printCalls([
  call("backend", () => ({ id: fixture().backend.id, offers: fixture().backend.offers, install: fixture().backend.install })),
  call("submit", () => record((backend) => { backend.agentInput.submit("h1", "hello"); return null; })),
  call("interrupt", () => record((backend) => { backend.agentInput.sendKeys("h1", ["C-c"]); return null; })),
  call("keys", () => record((backend) => { backend.agentInput.sendKeys("h1", ["Escape", "C-a", "é"]); return null; })),
  call("placementCreate", () => record((backend) => backend.placement.open({ cwd: "/work", workspace: "w1" }), { "terminal create --worktree id:w1": { handle: "h3", tabId: "t2" } })),
  call("placementSplit", () => record((backend) => backend.placement.open({ cwd: "/work", targetHandle: "h1", split: "right" }), { "terminal split --terminal h1 --direction horizontal": { handle: "h4" } })),
  call("inventory", () => record((backend) => backend.placementInventory.list())),
  call("screen", () => record((backend) => backend.screen.read("h1", 1), { "terminal read --terminal h1 --screen": { tail: ["a", "b"] } })),
  call("groups", () => record((backend) => backend.groupHome.list())),
  call("move", () => record((backend) => { backend.groupHome.move({ handle: "h1", group: "t2", split: "right" }); return null; })),
]);
