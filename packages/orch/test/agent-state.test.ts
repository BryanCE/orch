import { describe, expect, test } from "bun:test";
import { displayStatusState } from "../src/agent-state.ts";

describe("agent state", () => {
  test("dead rows never display stale live state", () => {
    expect(displayStatusState({ state: "working", alive: false, exited: false })).toBe("exited");
    expect(displayStatusState({ state: "working", alive: true, exited: false })).toBe("working");
  });
});
