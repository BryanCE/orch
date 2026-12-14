#!/usr/bin/env bun
import { claimIdentity, registerSession } from "../../../../src/daemon/server/session-registry.ts";
import type { ParamsOf } from "../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const claim: ParamsOf<"register-session"> = {
  token: "wrong-token",
  pid: 1,
  sessionToken: "session-token",
  harness: "pi",
  cwd: "/work/project",
  plexerEnv: {},
};
const claimIdentityParams = (id: string): ParamsOf<"claim-identity"> => ({
  id,
  token: "wrong-token",
  pid: 1,
  sessionToken: "session-token",
  harness: "pi",
  cwd: "/work/project",
  plexerEnv: {},
});

printCalls([
  call("registerSession", (params: ParamsOf<"register-session">, daemonToken: string) => registerSession(orchDir, params, daemonToken), claim, "daemon-token"),
  ...["lead", "worker-a", "worker-b", "gone", "nobody"].map((id) => call(
    "claimIdentity",
    (params: ParamsOf<"claim-identity">, daemonToken: string) => claimIdentity(orchDir, params, daemonToken),
    claimIdentityParams(id),
    "daemon-token",
  )),
]);
