import { afterEach, describe, expect, test } from "bun:test";
import { decideGrant } from "../src/daemon/server/handlers/grant.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { pendingGrantRequest, recordGrantRequest } from "../src/store/grant-rows.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { GrantAction } from "../src/types/store.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

/** Only the human decides a grant; with signatures required, only orch-guard's signed path approves. */

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

const ACTION: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo" } };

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

  test("the operator approves in a terminal while signatures are off", () => {
    const { dir, id } = pendingRequest();
    expect(decideGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, decision: "approve", actorIsOperator: true })).toMatchObject({ id, decision: "approve" });
  });

  test("with signatures required, even the operator is sent to orch-guard", () => {
    const { dir, id } = pendingRequest();
    const required = { ...SETTINGS_DEFAULTS.grants, require_signature: true };
    expect(() => decideGrant(dir, required, { target: id, decision: "approve", actorIsOperator: true })).toThrow(`run 'orch-guard grant ${id}'`);
    expect(pendingGrantRequest(dir, id)).not.toBeNull();
  });
});
