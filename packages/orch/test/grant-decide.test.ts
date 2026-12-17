import { afterEach, describe, expect, test } from "bun:test";
import { decideGrant as decideGrantWithEnvironment } from "../src/daemon/server/handlers/grant.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { closeAllStores } from "../src/store/connection.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { GrantAction } from "../src/types/store.ts";
import { chooseSigning, humanKey, chooseOrchGrants, testGuard } from "./helpers/signing.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const decideGrant = (dir: OrchDir, settings: typeof SETTINGS_DEFAULTS.grants, params: Parameters<typeof decideGrantWithEnvironment>[2]) => decideGrantWithEnvironment(dir, settings, params, () => process.env.ORCH_GARM_BINARY, () => ({ ...process.env }));

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

const ACTION: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo" } };
/** A request pending in a fresh orch dir, asked after `choose` set the layer up: a request lives in
 *  the layer that took it. */
function pendingRequest(choose: (dir: OrchDir) => void = () => undefined): { readonly dir: OrchDir; readonly id: string } {
  const dir = tempOrchDir("orch-grant-decide-");
  dirs.push(dir);
  choose(dir);
  return { dir, id: testGuard(dir).request(ACTION, null, false).id };
}

describe("deciding a grant", () => {
  test("an agent's or a session's approval is refused, and the request stays pending", () => {
    const { dir, id } = pendingRequest();
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: false })).toThrow("only the human decides grant");
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "deny" })).toThrow("only the human decides grant");
    expect(testGuard(dir).pending().some((request) => request.id === id)).toBe(true);
  });
  test("with nothing chosen, even the operator's approval is refused, and says to choose", () => {
    const { dir, id } = pendingRequest();
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toThrow("choose how grants are approved first");
    expect(testGuard(dir).pending().some((request) => request.id === id)).toBe(true);
  });
  test("with orch's own grants, the operator approves in a terminal", () => {
    const { dir, id } = pendingRequest();
    chooseOrchGrants(dir);
    expect(decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toMatchObject({ id, decision: "approve" });
  });
  test("with a signer set, even the operator's plain approval is refused, and orch grant signs instead", () => {
    const { dir, id } = pendingRequest((d) => chooseSigning(d, "tpm", humanKey().enrolled));
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toThrow(`run 'orch grant ${id}' in your own terminal`);
    expect(testGuard(dir).pending().some((request) => request.id === id)).toBe(true);
  });
});
