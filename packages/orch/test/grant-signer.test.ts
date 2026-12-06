import { afterEach, describe, expect, test } from "bun:test";
import { readSigner, setSigner, testSigner } from "../src/daemon/server/handlers/grant-signer.ts";
import { approveSignedGrantRpc, challengeGrant } from "../src/daemon/server/handlers/grant.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { closeAllStores } from "../src/store/connection.ts";
import type { OrchDir } from "../src/types/core.ts";
import { chooseSigning, humanKey, signChallenge, signingOff, testGuard } from "./helpers/signing.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

function setup(): OrchDir {
  const dir = tempOrchDir("orch-grant-signer-");
  dirs.push(dir);
  return dir;
}

describe("the grant signer", () => {
  test("only the operator sets a signer", () => {
    const dir = setup();
    expect(() => setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: humanKey().enrolled })).toThrow("only the human sets the signer");
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants)).toEqual({ signing: null });
  });

  test("with none set, a new signer is told the name to enroll under", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: null, actorIsOperator: true })).toEqual({ state: "ready", keyName: "orch-guard" });
  });

  test("with none set, the operator's key becomes the signer", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: humanKey().enrolled, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "orch-guard" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing).toMatchObject({ kind: "tpm", keyName: "orch-guard" });
  });

  test("a set signer is not turned off without its signature", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    const result = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true });
    expect(result.state).toBe("needs-approval");
    if (result.state !== "needs-approval") throw new Error("expected approval");
    expect(testGuard(dir).pending().find((r) => r.id === result.requestId)).toMatchObject({ kind: "guard.signing", params: { to: "off" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing?.kind).toBe("tpm");
  });

  test("with nothing chosen, the operator turns signing off without a signature", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "off" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants)).toEqual({ signing: { kind: "off" } });
  });

  test("with signing off, the operator sets a signer without a signature", () => {
    const dir = setup();
    signingOff(dir);
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: humanKey().enrolled, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "orch-guard" } });
  });

  test("a set signer turns off only with its own signature", () => {
    const dir = setup();
    const human = humanKey();
    chooseSigning(dir, "tpm", human.enrolled);
    const first = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true });
    if (first.state !== "needs-approval") throw new Error("expected approval");
    const challenge = challengeGrant(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, actorIsOperator: true });
    approveSignedGrantRpc(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, nonce: challenge.nonce, signature: signChallenge(human, challenge.nonce, challenge.action), actorIsOperator: true });
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "off" } });
  });

  test("another key's signature does not turn it off", () => {
    const dir = setup();
    const human = humanKey();
    chooseSigning(dir, "tpm", human.enrolled);
    const first = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "off", key: null, actorIsOperator: true });
    if (first.state !== "needs-approval") throw new Error("expected approval");
    const challenge = challengeGrant(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, actorIsOperator: true });
    expect(() => approveSignedGrantRpc(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, nonce: challenge.nonce, signature: signChallenge(humanKey(), challenge.nonce, challenge.action), actorIsOperator: true })).toThrow("not approved");
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing?.kind).toBe("tpm");
  });
});

describe("orch grant test", () => {
  test("only the operator tests the signer", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null })).toThrow("only the human tests the signer");
  });

  test("with nothing chosen or signing off, there is nothing to test", () => {
    const dir = setup();
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("no signer is chosen");
    signingOff(dir);
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("signing is off");
  });

  test("the test asks for a signature over an action that approves nothing", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    const asked = testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true });
    if (asked.state !== "asked") throw new Error("expected the test to ask");
    expect(asked.signer).toBe("tpm");
    expect(testGuard(dir).pending().find((r) => r.id === asked.requestId)).toMatchObject({ kind: "signer.test", params: { test: asked.test } });
  });

  test("an approval nobody signed fails the test", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    const asked = testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true });
    if (asked.state !== "asked") throw new Error("expected the test to ask");
    expect(testSigner(dir, SETTINGS_DEFAULTS.grants, { test: asked.test, actorIsOperator: true })).toEqual({ state: "used", accepted: false });
  });
});
