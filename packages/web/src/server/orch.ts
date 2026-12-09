import { createServerFn } from "@tanstack/react-start";

import { daemonRpc, down, type DaemonDown } from "./daemon";
import { callerCredential } from "@orch/identity/credential.ts";
import { projectFleet, projectHistory, type AgentGroup, type Space } from "@/lib/fleet";
import { fleetStatusOf } from "@/lib/status-row";
import type { LifecycleVerb } from "@orch/types/adapter.ts";
import type { ResultOf } from "@orch/daemon/client/protocol.ts";

// Every export here is a server function, so the TanStack Start plugin strips this
// module's body from the client bundle. Adding a plain exported function pulls
// ./daemon — and node:net with it — into the browser chunk, which kills hydration.

interface DaemonUp { daemon: "up" }
export interface DaemonEndpoint { transport: "unix" | "tcp"; address: string }
export type DaemonHome = "same-host" | "wsl" | "remote";
interface DaemonWhere {
  home: DaemonHome;
  endpoint: DaemonEndpoint;
}
type DaemonStatus = DaemonDown | (DaemonUp & { running: true; startedAt?: string; where: DaemonWhere });
export interface FleetSnapshot {
  daemon: "up";
  /** Live work, grouped by orch's space. */
  spaces: Space[];
  /** Ended work, grouped by the agent that spawned it. */
  history: AgentGroup[];
}
type FleetResult = DaemonDown | FleetSnapshot;

type SendAck = ResultOf<"answer">;

interface AgentQuestion {
  key: string;
  name: string | null;
  text: string | null;
  askedAt: number | null;
}

/**
 * Which machine orchd sits on, relative to this web server. A unix socket is one
 * filesystem, so it is the same host. A Windows web server that reached a daemon
 * holding a unix socket crossed loopback into WSL — the standing setup here.
 */
function daemonHome(endpoint: DaemonEndpoint, daemonTransport: string): DaemonHome {
  if (endpoint.transport === "unix") return "same-host";
  if (process.platform === "win32" && endpoint.transport === "tcp" && daemonTransport.startsWith("/")) return "wsl";
  return "remote";
}

export const getDaemonStatus = createServerFn({ method: "GET" }).handler(async (): Promise<DaemonStatus> => {
  try {
    const result = await daemonRpc("daemon-status", undefined);
    const endpoint: DaemonEndpoint = result.tcpEndpoint === undefined
      ? { transport: "unix", address: result.socket }
      : { transport: "tcp", address: result.tcpEndpoint };
    return {
      daemon: "up",
      running: true,
      startedAt: result.startedAt,
      where: { home: daemonHome(endpoint, result.socket), endpoint },
    };
  } catch (error) {
    return down(error);
  }
});

type SendAcceptedResult = ResultOf<"steer"> & { ok: true };

interface MessageUnavailable {
  ok: false;
  accepted: false;
  reason: "message-unavailable";
}

type SendResult = SendAcceptedResult | MessageUnavailable | DaemonDown;

/**
 * Send text to one agent. `steer` interrupts the current turn; `dispatch` deliberately
 * clears the session before sending. `message` is unavailable here because a web
 * request has no orch agent identity to provide as the daemon's `from` parameter.
 */
export const sendToAgent = createServerFn({ method: "POST" })
  .validator((input: { key: string; text: string; kind: "message" | "steer" | "dispatch" }) => input)
  .handler(async ({ data }): Promise<SendResult> => {
    if (data.kind === "message") return { ok: false, accepted: false, reason: "message-unavailable" };
    try {
      const method = data.kind === "steer" ? "steer" : "dispatch";
      const result = await daemonRpc(method, { target: data.key, text: data.text, caller: callerCredential() });
      return { ok: true, ...result };
    } catch (error) {
      return down(error);
    }
  });

/** Read the merged pane + presence view from orchd. */
export const getFleet = createServerFn({ method: "GET" }).handler(async (): Promise<FleetResult> => {
  try {
    const result = await daemonRpc("status", { caller: null });
    const fleet = fleetStatusOf(result);
    return {
      daemon: "up",
      spaces: projectFleet(fleet),
      history: projectHistory(fleet),
    };
  } catch (error) {
    return down(error);
  }
});

export const answerAgent = createServerFn({ method: "POST" })
  .validator((input: { key: string; text: string; questionId?: string }) => input)
  .handler(async ({ data }): Promise<SendAck | DaemonDown> => {
    try {
      return await daemonRpc("answer", { target: data.key, text: data.text, ...(data.questionId === undefined ? {} : { questionId: data.questionId }), caller: callerCredential() });
    } catch (error) {
      return down(error);
    }
  });

// The daemon exposes reset, reload and restart here; closing and aborting agents have
// no daemon capability and therefore are not browser controls yet.
export const controlAgent = createServerFn({ method: "POST" })
  .validator((input: { key: string; verb: LifecycleVerb }) => input)
  .handler(async ({ data }): Promise<ResultOf<"lifecycle"> | ResultOf<"clear-session"> | DaemonDown> => {
    try {
      if (data.verb === "reset") return await daemonRpc("clear-session", { target: data.key, caller: callerCredential() });
      return await daemonRpc("lifecycle", { target: data.key, request: data.verb === "restart"
        ? { verb: "restart", harness: null, model: null, thinking: null, form: null }
        : { verb: "reload" }, caller: callerCredential() });
    } catch (error) {
      return down(error);
    }
  });

export const setAgentModel = createServerFn({ method: "POST" })
  .validator((input: { key: string; model: string }) => input)
  .handler(async ({ data }): Promise<{ ok: true; applied: string } | DaemonDown> => {
    try {
      return await daemonRpc("set-model", { target: data.key, model: data.model, caller: callerCredential() });
    } catch (error) {
      return down(error);
    }
  });

export const getQuestions = createServerFn({ method: "GET" }).handler(async (): Promise<{ daemon: "up"; questions: AgentQuestion[] } | DaemonDown> => {
  try {
    const result = await daemonRpc("questions", { caller: callerCredential() });
    return {
      daemon: "up",
      questions: result.questions.map((question) => ({
        key: question.key,
        name: question.name,
        text: question.question,
        askedAt: question.askedAt,
      })),
    };
  } catch (error) {
    return down(error);
  }
});
