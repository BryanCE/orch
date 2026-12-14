// parity: live
import { call, printCalls, type ParityCall } from "../../calls.ts";
import { getAdapter } from "../../../../src/adapters/registry.ts";
import { holdsSession, requireSessionDriver, sessionDriver, sharesProcess, terminalAttach, terminalClientEnv } from "../../../../src/daemon/server/session-agents.ts";
import type { AgentAdapter } from "../../../../src/types/adapter.ts";
import type { FormId } from "../../../../src/types/form.ts";

const ADAPTER_IDS = ["codex", "opencode"];
const FORMS: FormId[] = ["tui", "oneshot", "acp", "server"];
const KEYS = ["", "agent-1", "agent-é"];

/** The real registry adapter `id`, with its acp role or its server role dropped when asked. */
function adapterOf(id: string, noAcp: boolean, noServer: boolean): AgentAdapter {
  const base = getAdapter(id);
  if (base === undefined) throw new Error(`no adapter ${id}`);
  return { ...base, ...(noAcp ? { acp: null } : {}), ...(noServer ? { server: null } : {}) };
}

const cases: ParityCall[] = [];
for (const id of ADAPTER_IDS) {
  for (const noAcp of [false, true]) {
    for (const noServer of [false, true]) {
      for (const form of FORMS) {
        cases.push(call("sessionDriver", (a: string, f: FormId, x: boolean, y: boolean) => sessionDriver(adapterOf(a, x, y), f) !== null, id, form, noAcp, noServer));
        cases.push(call("requireSessionDriver", (a: string, f: FormId, x: boolean, y: boolean) => {
          requireSessionDriver(adapterOf(a, x, y), f);
          return true;
        }, id, form, noAcp, noServer));
      }
      cases.push(call("terminalAttach", (a: string, x: boolean, y: boolean) => terminalAttach(adapterOf(a, x, y)) !== null, id, noAcp, noServer));
      for (const form of [null, ...FORMS]) {
        cases.push(call("terminalClientEnv", (a: string, f: FormId | null, x: boolean, y: boolean) => terminalClientEnv(adapterOf(a, x, y), f), id, form, noAcp, noServer));
      }
    }
  }
}
for (const key of KEYS) {
  cases.push(call("sharesProcess", sharesProcess, key));
  cases.push(call("holdsSession", holdsSession, key));
}
printCalls(cases);
