import { afterEach, describe, expect, test } from "bun:test";
import { decideGrant } from "../src/daemon/server/handlers/grant.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { pendingGrantRequest, recordGrantRequest } from "../src/store/grant-rows.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { GrantAction, GrantSigner } from "../src/types/store.ts";
import { chooseSigning, signingOff } from "./helpers/signing.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

/** Only the human decides a grant. Until the human chooses how, none is approved; with signing off a
 *  terminal's answer approves one; with a signer set, only a signature does. */

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

const ACTION: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo" } };
const SIGNER: GrantSigner = {
  kind: "tpm",
  keyName: "orch-guard",
  key: { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true },
  chosenAt: 1,
};

function pendingRequest(): { readonly dir: OrchDir; readonly id: string } {
  const dir = tempOrchDir("orch-grant-decide-");
  dirs.push(dir);
  return { dir, id: recordGrantRequest(dir, ACTION, null).id };
}

describe("deciding a grant", () => {
  test("an agent's or a session's approval is refused, and the request stays pending", () => {
    const { dir, id } = pendingRequest();
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: false })).toThrow("only the human decides grant");
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "deny" })).toThrow("only the human decides grant");
    expect(pendingGrantRequest(dir, id)).not.toBeNull();
  });

  test("with nothing chosen, even the operator's approval is refused, and says to choose", () => {
    const { dir, id } = pendingRequest();
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toThrow("choose how grants are approved first");
    expect(pendingGrantRequest(dir, id)).not.toBeNull();
  });

  test("with signing off by choice, the operator approves in a terminal", () => {
    const { dir, id } = pendingRequest();
    signingOff(dir);
    expect(decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toMatchObject({ id, decision: "approve" });
  });

  test("with a signer set, even the operator's plain approval is refused, and orch grant signs instead", () => {
    const { dir, id } = pendingRequest();
    chooseSigning(dir, SIGNER);
    expect(() => decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toThrow(`run 'orch grant ${id}' in your own terminal`);
    expect(pendingGrantRequest(dir, id)).not.toBeNull();
  });
});
