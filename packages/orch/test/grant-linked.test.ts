import { afterEach, describe, expect, test } from "bun:test";
import { decideOriginRequest, forHostAction, originGrants, originRequests } from "../src/grants/origin.ts";
import { peerGrant } from "../src/daemon/server/handlers/grant-linked.ts";
import type { ParamsOf } from "../src/protocol/methods.ts";
import { hostIdFrom } from "../src/host.ts";
import { closeAllStores } from "../src/store/connection.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { GrantAction } from "../src/types/store.ts";
import type { GrantRequest } from "../src/protocol/shapes/grants.ts";
import { chooseOrchGrants, testGuard } from "./helpers/signing.ts";
import { localContext, peerContext } from "./helpers/rpc-context.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const dirs: OrchDir[] = [];
afterEach(() => {
  closeAllStores();
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

const ACTION: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo" } };
const A = hostIdFrom("host0001");
const OTHER = hostIdFrom("host0002");
const now = (): number => 1_000;

function freshDir(): OrchDir {
  const dir = tempOrchDir("orch-grant-linked-");
  dirs.push(dir);
  return dir;
}

/** A fresh orch dir with one request its agent's gate asked, held for host A to decide. */
function heldForA(): { readonly dir: OrchDir; readonly id: string } {
  const dir = freshDir();
  return { dir, id: originGrants(dir, A, now).request(ACTION, "agent-b", false).id };
}

describe("grants for a linked host", () => {
  test("a request held for the asking host is not this host's to answer", () => {
    const { dir } = heldForA();
    expect(testGuard(dir).pending()).toEqual([]);
    const held = originRequests(dir, A);
    expect(held).toHaveLength(1);
    expect(held[0]?.params).toEqual(ACTION.params);
  });

  test("only the asking host's approval passes, once", () => {
    const { dir, id } = heldForA();
    expect(decideOriginRequest(dir, id, A, { decision: "approve", ttlMs: 500 }, 1_000)).toBe(1_500);
    expect(originGrants(dir, A, now).spend(ACTION, "agent-b")).toBe(true);
    expect(originGrants(dir, A, now).spend(ACTION, "agent-b")).toBe(false);
    expect(testGuard(dir).spend(ACTION, null)).toBe(false);
  });

  test("another host cannot decide it", () => {
    const { dir, id } = heldForA();
    expect(() => decideOriginRequest(dir, id, OTHER, { decision: "deny" }, 1_000)).toThrow("no grant request");
    expect(originRequests(dir, A).map((request) => request.id)).toEqual([id]);
  });

  test("a denial leaves nothing to spend", () => {
    const { dir, id } = heldForA();
    expect(decideOriginRequest(dir, id, A, { decision: "deny" }, 1_000)).toBeNull();
    expect(originGrants(dir, A, now).spend(ACTION, null)).toBe(false);
    expect(originRequests(dir, A)).toEqual([]);
  });

  test("the origin guard refuses every human decision", () => {
    const guard = originGrants(freshDir(), A, now);
    expect(() => guard.approve("x")).toThrow("decided on the host that asked");
    expect(() => guard.deny("x")).toThrow("decided on the host that asked");
    expect(() => guard.challenge("x")).toThrow("decided on the host that asked");
  });

  test("peer-grant takes only the asking host", () => {
    const { dir, id } = heldForA();
    const decided: ParamsOf<"peer-grant"> = { id, decided: { decision: "deny" } };
    expect(() => peerGrant(dir, decided, localContext(), () => Date.now())).toThrow("only a linked host's orchd");
    expect(() => peerGrant(dir, decided, peerContext("host0002"), () => Date.now())).toThrow("no grant request");
    expect(peerGrant(dir, decided, peerContext("host0001"), () => Date.now())).toEqual({ id, expiresAt: null });
  });

  test("the human's approval here for a linked host is not listed as a request", () => {
    const dir = freshDir();
    chooseOrchGrants(dir);
    const guard = testGuard(dir);
    const linked: GrantRequest = { id: "abcd1234", kind: "command.run", params: ACTION.params, requestedBy: null, requestedAt: 0 };
    const asked = guard.request(forHostAction(linked, "lab"), null, true);
    expect(guard.pending()).toEqual([]);
    expect(typeof guard.approve(asked.id)).toBe("number");
    expect(guard.spend(forHostAction(linked, "lab"), null)).toBe(true);
  });
});
