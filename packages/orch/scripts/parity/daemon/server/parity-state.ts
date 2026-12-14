/** What every handler parity script starts from: a store seeded in the directory the Go test passes,
 *  and an idle daemon state over it with default settings. No server, loop or timer runs. */
import { cpSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { hostIdFrom } from "../../../../src/host.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { DaemonState } from "../../../../src/daemon/server/state.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import type { RpcRequestContext } from "../../../../src/types/daemon.ts";
import { idleDaemonState } from "../../../../test/helpers/daemon-state.ts";
import { testDaemonServices } from "../../../../test/helpers/services.ts";
import { storeFixture } from "../../store/fixture.ts";

/** Seeds the store in the directory named by the script's one argument and returns the daemon state over it. */
export function seededState(): { readonly orchDir: OrchDir; readonly state: DaemonState } {
  const dir = process.argv[2];
  if (dir === undefined) throw new Error("usage: bun <parity script> <empty directory>");
  const orchDir = orchDirAt(resolve(dir));
  storeFixture(orchDir);
  return { orchDir, state: idleDaemonState(testDaemonServices({ orchDir, settings: {} }), orchDir) };
}

/** Seeds Go's directory, then returns a daemon state over an isolated copy for calls that write. */
export function scratchState(): { readonly orchDir: OrchDir; readonly state: DaemonState } {
  const seeded = seededState();
  const copy = mkdtempSync(join(tmpdir(), "orch-parity-"));
  cpSync(seeded.orchDir, copy, { recursive: true });
  const orchDir = orchDirAt(copy);
  return { orchDir, state: idleDaemonState(testDaemonServices({ orchDir, settings: {} }), orchDir) };
}

/** The launch credential of the agent `id`: orch launched it, so its id is the whole identity and no process is read. */
export function launched(id: string): { readonly launch: string; readonly session: null; readonly pid: number } {
  return { launch: id, session: null, pid: 1 };
}

const screens: RpcRequestContext["screens"] = {
  open: () => undefined,
  push: () => undefined,
  source: () => ({ input: () => undefined, resize: () => undefined, refresh: () => undefined, release: () => undefined }),
  attached: () => false,
  close: () => undefined,
  closeAll: () => undefined,
};

/** The context of a request from this machine: no peer, no screen attached, nothing run after the reply. */
export function localRequest(): RpcRequestContext {
  return { transport: "unix", screens, afterReply: () => undefined };
}

/** The context of a request that arrived over the link from the host `peer`. */
export function linkedRequest(peer: string): RpcRequestContext {
  return { ...localRequest(), peer: hostIdFrom(peer) };
}
