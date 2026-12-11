import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { governedParams, stampGovernance } from "../src/daemon/server/governance.ts";
import { hostIdentity } from "../src/hosts/identity.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { CallerCredential } from "../src/protocol/shapes/caller.ts";
import type { Governance } from "../src/protocol/shapes/caller.ts";
import { isolateOrchEnv, restoreOrchEnv } from "./helpers/env.ts";
import { seedOrch } from "./helpers/agent.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { testServices } from "./helpers/services.ts";

function fixture(): { root: OrchDir; state: ReturnType<typeof idleDaemonState> } {
  const value = process.env.ORCH_DIR;
  if (value === undefined) throw new Error("ORCH_DIR is required");
  const root = orchDirAt(value);
  const services = testServices({ orchDir: root, settings: null });
  return { root, state: idleDaemonState(services, root) };
}

beforeEach(() => isolateOrchEnv());
afterEach(() => restoreOrchEnv());

describe("stampGovernance", () => {
  test("refuses a governed write that carries no credential", () => {
    const { state } = fixture();
    const params: Governance = { actor: "forged", actorIsOperator: true };
    expect(() => stampGovernance(state, params)).toThrow(/must carry the caller's credential/);
  });

  test("stamps an unclaimed launch credential as its agent, never the operator", () => {
    const { root, state } = fixture();
    const id = "seeded-orchestrator";
    seedOrch(root, id);
    const caller: CallerCredential = {
      launch: id,
      session: null,
      pid: 1,
    };
    const params: Governance = { caller };
    const stamped = stampGovernance(state, params);
    expect(stamped.actor).toBe(id);
    expect(stamped.actorIsOperator).toBe(false);
  });

  test("drops a forged actor when the caller resolves to nobody", () => {
    const { state } = fixture();
    const caller: CallerCredential = {
      launch: null,
      session: null,
      pid: 1,
    };
    const params: Governance = { caller, actor: "x" };
    const stamped = stampGovernance(state, params);
    expect("actor" in stamped).toBe(false);
  });

  test("rejects steal from a driving session", () => {
    const { state } = fixture();
    const caller: CallerCredential = {
      launch: null,
      session: { harnessId: "claude", sessionId: "tok", pid: 1 },
      pid: 1,
    };
    expect(() => stampGovernance(state, { caller, steal: true })).toThrow(/operator-only/);
  });
});

describe("governedParams", () => {
  test("a write a linked host's orchd asks for needs no credential and names no actor here", () => {
    const { state } = fixture();
    const params: Governance = { actor: "forged", actorSpace: "w1", actorIsOperator: true };
    expect(governedParams(state, params, hostIdentity().id)).toEqual({});
  });

  test("a local write with no credential is still refused", () => {
    const { state } = fixture();
    expect(() => governedParams(state, { actor: "forged" }, undefined)).toThrow(/must carry the caller's credential/);
  });
});
