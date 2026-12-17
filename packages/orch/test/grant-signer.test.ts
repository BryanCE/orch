import { afterEach, describe, expect, test } from "bun:test";
import { readSigner as readSignerWithEnvironment, setSigner as setSignerWithEnvironment, testSigner as testSignerWithEnvironment } from "../src/daemon/server/handlers/grant-signer.ts";
import { approveSignedGrantRpc as approveSignedGrantRpcWithEnvironment, challengeGrant as challengeGrantWithEnvironment } from "../src/daemon/server/handlers/grant.ts";
import { rmSync } from "node:fs";
import { garmDir } from "../src/grants/garm/binary.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { chooseGrantLayer } from "../src/store/grant-rows.ts";
import type { OrchDir } from "../src/types/core.ts";
import { chooseSigning, humanKey, signChallenge, chooseOrchGrants, testGuard } from "./helpers/signing.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const getenv = (name: string): string | undefined => process.env[name];
const environ = (): Readonly<Record<string, string | undefined>> => ({ ...process.env });
const readSigner = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants) => readSignerWithEnvironment(dir, settings, getenv, environ);
const setSigner = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants, params: Parameters<typeof setSignerWithEnvironment>[2]) => setSignerWithEnvironment(dir, settings, params, getenv, environ);
const testSigner = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants, params: Parameters<typeof testSignerWithEnvironment>[2]) => testSignerWithEnvironment(dir, settings, params, getenv, environ);
const challengeGrant = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants, params: Parameters<typeof challengeGrantWithEnvironment>[2]) => challengeGrantWithEnvironment(dir, settings, params, getenv, environ);
const approveSignedGrantRpc = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants, params: Parameters<typeof approveSignedGrantRpcWithEnvironment>[2]) => approveSignedGrantRpcWithEnvironment(dir, settings, params, getenv, environ);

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
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: null, actorIsOperator: true })).toEqual({ state: "ready", keyName: "garm" });
  });

  test("with none set, the operator's key becomes the signer", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: humanKey().enrolled, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "garm" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing).toMatchObject({ kind: "tpm", keyName: "garm" });
  });

  test("a garm signer does not give way to orch's own grants without its signature", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    const result = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "orch", key: null, actorIsOperator: true });
    expect(result.state).toBe("needs-approval");
    if (result.state !== "needs-approval") throw new Error("expected approval");
    expect(testGuard(dir).pending().find((r) => r.id === result.requestId)).toMatchObject({ kind: "garm.signing", params: { to: "off" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing?.kind).toBe("tpm");
  });

  test("with nothing chosen, the operator chooses orch's own grants without a signature", () => {
    const dir = setup();
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "orch", key: null, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "orch" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants)).toEqual({ signing: { kind: "orch" } });
  });

  test("with orch's own grants, the operator sets a garm signer without a signature", () => {
    const dir = setup();
    chooseOrchGrants(dir);
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "tpm", key: humanKey().enrolled, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "tpm", keyName: "garm" } });
  });

  test("a garm signer gives way to orch's own grants only with its own signature", () => {
    const dir = setup();
    const human = humanKey();
    chooseSigning(dir, "tpm", human.enrolled);
    const first = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "orch", key: null, actorIsOperator: true });
    if (first.state !== "needs-approval") throw new Error("expected approval");
    const challenge = challengeGrant(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, actorIsOperator: true });
    approveSignedGrantRpc(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, nonce: challenge.nonce, signature: signChallenge(human, challenge.nonce, challenge.action), actorIsOperator: true });
    expect(setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "orch", key: null, actorIsOperator: true })).toEqual({ state: "set", signing: { kind: "orch" } });
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants)).toEqual({ signing: { kind: "orch" } });
  });

  test("another key's signature does not move it", () => {
    const dir = setup();
    const human = humanKey();
    chooseSigning(dir, "tpm", human.enrolled);
    const first = setSigner(dir, SETTINGS_DEFAULTS.grants, { to: "orch", key: null, actorIsOperator: true });
    if (first.state !== "needs-approval") throw new Error("expected approval");
    const challenge = challengeGrant(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, actorIsOperator: true });
    expect(() => approveSignedGrantRpc(dir, SETTINGS_DEFAULTS.grants, { target: first.requestId, nonce: challenge.nonce, signature: signChallenge(humanKey(), challenge.nonce, challenge.action), actorIsOperator: true })).toThrow("not approved");
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing?.kind).toBe("tpm");
  });

  test("garm wins: while it holds a signer, a choice of orch's own grants written into the store approves nothing plain", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    chooseGrantLayer(dir, "orch", Date.now());
    expect(readSigner(dir, SETTINGS_DEFAULTS.grants).signing?.kind).toBe("tpm");
    const id = testGuard(dir).request({ kind: "command.run", params: { command: "ssh prod" } }, null, false).id;
    expect(() => testGuard(dir).approve(id)).toThrow();
    expect(testGuard(dir).spend({ kind: "command.run", params: { command: "ssh prod" } }, null)).toBe(false);
  });

  test("a chosen garm whose history was deleted refuses everything, and says so", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    rmSync(garmDir(dir), { recursive: true, force: true });
    expect(() => readSigner(dir, SETTINGS_DEFAULTS.grants)).toThrow("changed outside garm");
    expect(() => testGuard(dir)).toThrow("changed outside garm");
  });
});

describe("orch grant test", () => {
  test("only the operator tests the signer", () => {
    const dir = setup();
    chooseSigning(dir, "tpm", humanKey().enrolled);
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null })).toThrow("only the human tests the signer");
  });

  test("with nothing chosen or orch's own grants, there is nothing to test", () => {
    const dir = setup();
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("no signer is chosen");
    chooseOrchGrants(dir);
    expect(() => testSigner(dir, SETTINGS_DEFAULTS.grants, { test: null, actorIsOperator: true })).toThrow("orch's own grants take no signature");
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
