import { afterEach, describe, expect, test } from "bun:test";
import { readSigner, setSigner, testSigner } from "../src/daemon/server/handlers/grant-signer.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { ensureHost } from "../src/store/agent-rows.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { approveGrantRequest, pendingGrantRequest } from "../src/store/grant-rows.ts";
import { putGrantSigning } from "../src/store/grant-signer-rows.ts";
import { hostIdentity } from "../src/hosts/identity.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { GrantSigner } from "../src/types/store.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

const SIGNER: GrantSigner = {
  kind: "tpm",
  keyName: "orch-guard",
  key: { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true },
  chosenAt: 1,
};

function setup(): OrchDir {
  const dir = tempOrchDir("orch-grant-signer-");
  dirs.push(dir);
  ensureHost(dir, hostIdentity(), Date.now());
  return dir;
}

describe("the grant signer", () => {
  test("only the operator sets a signer", () => {
    const dir = setup();
    expect(() => setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: SIGNER.key })).toThrow("only the human sets the signer");
    expect(readSigner(dir)).toEqual({ signing: null });
  });

  test("with none set, a new signer is told the name to enroll under", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: null, actorIsOperator: true })).toEqual({ state: "ready", keyName: "orch-guard" });
  });

  test("with none set, the operator's key becomes the signer", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: SIGNER.key, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "orch-guard" } });
    expect(readSigner(dir).signing).toMatchObject({ kind: "tpm", keyName: "orch-guard" });
  });

  test("a set signer is not turned off without its signature", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, SIGNER);
    const result = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true });
    expect(result.state).toBe("needs-approval");
    if (result.state !== "needs-approval") throw new Error("expected approval");
    expect(pendingGrantRequest(dir, result.requestId)).toMatchObject({ kind: "signer.change", params: { to: "off" } });
    expect(readSigner(dir).signing?.kind).toBe("tpm");
  });

  test("with nothing chosen, the operator turns signing off without a signature", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "off" } });
    expect(readSigner(dir)).toEqual({ signing: { kind: "off" } });
  });

  test("with signing off, the operator sets a signer without a signature", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, { kind: "off", chosenAt: 1 });
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: SIGNER.key, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "orch-guard" } });
  });

  test("an approval nobody signed never retires a signer", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, SIGNER);
    const first = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true });
    if (first.state !== "needs-approval") throw new Error("expected approval");
    approveGrantRequest(dir, first.requestId, hostIdentity().id, SETTINGS_DEFAULTS.grants.approval_ttl_ms);
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true }).state).toBe("needs-approval");
    expect(readSigner(dir).signing?.kind).toBe("tpm");
  });
});

describe("orch grant test", () => {
  test("only the operator tests the signer", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, SIGNER);
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null })).toThrow("only the human tests the signer");
  });

  test("with nothing chosen or signing off, there is nothing to test", () => {
    const dir = setup();
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("no signer is chosen");
    putGrantSigning(dir, hostIdentity().id, { kind: "off", chosenAt: 1 });
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("signing is off");
  });

  test("the test asks for a signature over an action that approves nothing", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, SIGNER);
    const asked = testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true });
    if (asked.state !== "asked") throw new Error("expected the test to ask");
    expect(asked.signer).toBe("tpm");
    expect(pendingGrantRequest(dir, asked.requestId)).toMatchObject({ kind: "signer.test", params: { test: asked.test } });
  });

  test("an approval nobody signed fails the test", () => {
    const dir = setup();
    putGrantSigning(dir, hostIdentity().id, SIGNER);
    const asked = testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true });
    if (asked.state !== "asked") throw new Error("expected the test to ask");
    approveGrantRequest(dir, asked.requestId, hostIdentity().id, SETTINGS_DEFAULTS.grants.approval_ttl_ms);
    expect(testSigner(dir, SETTINGS_DEFAULTS.grants, { test: asked.test, actorIsOperator: true })).toEqual({ state: "used", accepted: false });
  });
});
