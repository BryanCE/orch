import { projectRoot } from "../../src/util.ts";
import { callerCredential } from "../../src/identity/credential.ts";
import type { OrchDir } from "../../src/types/core.ts";
import { launchCredential } from "../../src/identity/launch.ts";
import { peerView } from "../../src/daemon/server/peer-view.ts";
import type { PeerView } from "../../src/protocol/shapes/fleet.ts";
import type { DaemonLink } from "../../src/types/agent.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "../../src/protocol/methods.ts";
import { TEST_HERE } from "./host.ts";

type AskHandlers = Partial<{ [M in RpcMethod]: (params: ParamsOf<M>) => ResultOf<M> }>;

export function askFrom(table: AskHandlers): DaemonLink["ask"] {
  return (method, params) => {
    const handler = table[method];
    return Promise.resolve(handler === undefined ? undefined : handler(params));
  };
}

/** A DaemonLink that accepts everything, forwards nothing, and answers nothing —
 *  the shape a bridge sees when orchd is absent. */
export function daemonClientForPeers(directory: OrchDir, keys: string[]): DaemonLink {
  return {
    ...stubDaemonLink(),
    ask: askFrom({
      "peer-view": (params) => peerView(TEST_HERE, 
        directory,
        params.ownKey,
        (params.keys ?? []).length ? params.keys ?? [] : keys,
        params.allSpaces === true,
        params.projectRoot,
      ),
    }),
  };
}

export function daemonClientForPeerView(view: PeerView): DaemonLink {
  return {
    ...stubDaemonLink(),
    ask: askFrom({ "peer-view": () => view }),
  };
}

export function stubDaemonLink(): DaemonLink {
  return {
    caller: () => callerCredential((name: string) => process.env[name]), launchKey: () => launchCredential((name: string) => process.env[name]), project: () => projectRoot((name: string) => process.env[name]),
    isAcked: () => false,
    markAcked: () => undefined,
    ask: () => Promise.resolve(undefined),
    identify: () => Promise.resolve(launchCredential((name: string) => process.env[name]) ?? undefined),
    attach: () => undefined,
    detach: () => undefined,
    attached: () => false,
    postAck: () => Promise.resolve(true),
    postQuestion: () => Promise.resolve(),
    postControlOutcome: () => Promise.resolve(true),
    reportStatus: () => Promise.resolve(true),
    reportResult: () => Promise.resolve(true),
  };
}
