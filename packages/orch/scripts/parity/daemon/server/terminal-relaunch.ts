import { callAsync, printCalls } from "../../calls.ts";
import { FakePanedBackend } from "../../../../test/helpers/backend.ts";
import { seededState } from "./parity-state.ts";
import { clearPrompt } from "../../../../src/daemon/server/terminal-relaunch.ts";
import type { AgentInputRole, BackendHandle } from "../../../../src/types/backend.ts";

const { state } = seededState();

async function clear(handle: string): Promise<{ readonly handle: string; readonly keys: readonly (readonly string[])[] }> {
  const keys: string[][] = [];
  const input: AgentInputRole = {
    shell: "posix",
    sendKeys: (target, sent) => { keys.push([...sent]); if (String(target) !== handle) throw new Error("wrong handle"); },
    submit: () => undefined,
    focus: () => undefined,
  };
  const backend = new FakePanedBackend();
  const backendHandle: BackendHandle = handle;
  const pane = { backend, input, handle: backendHandle };
  await clearPrompt(state, pane);
  return { handle, keys };
}

printCalls([await callAsync("clearPrompt", clear, "pane-a")]);
