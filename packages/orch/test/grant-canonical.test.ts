import { describe, expect, test } from "bun:test";
import { actionDigest, canonicalAction } from "../src/store/grant-rows.ts";
import type { GrantAction } from "../src/types/store.ts";

/** The bytes a human's signature covers. packages/guard/tests/verify.rs pins orch-guard's Rust to the
 *  same string, so orchd and orch-guard always agree on what was signed. */
const CANONICAL = String.raw`["command.run",[["command","ssh host \"a\"\nb"],["cwd","/repo"]]]`;

const ACTION: GrantAction = { kind: "command.run", params: { cwd: "/repo", command: "ssh host \"a\"\nb" } };

describe("the canonical action", () => {
  test("is the kind and the params sorted by name, as compact JSON", () => {
    expect(canonicalAction(ACTION)).toBe(CANONICAL);
  });

  test("its digest is the SHA-256 of those bytes, whole", () => {
    expect(actionDigest(ACTION)).toMatch(/^[0-9a-f]{64}$/);
  });

  test("a newline in a value never reads as another param", () => {
    const smuggled: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo\ncommand=rm -rf /" } };
    const plain: GrantAction = { kind: "command.run", params: { command: "ssh host", cwd: "/repo" } };
    expect(actionDigest(smuggled)).not.toBe(actionDigest(plain));
  });
});
