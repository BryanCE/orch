import { describe, expect, test } from "bun:test";
import { editedKey, editedKeys, settingsEdits } from "../src/settings/edits.ts";

describe("settingsEdits", () => {
  test("sets a nested leaf", () => expect(settingsEdits("settings.json", '{"a":1,"b":{"c":2}}', '{"a":1,"b":{"c":3}}')).toEqual([{ kind: "set", path: "b.c", value: 3 }]));
  test("creates a missing file", () => expect(settingsEdits("settings.json", null, '{"fleet":{"max_depth":2}}')).toEqual([{ kind: "set", path: "fleet.max_depth", value: 2 }]));
  test("drops one leaf", () => expect(settingsEdits("settings.json", '{"fleet":{"max_depth":2,"cross_space":true}}', '{"fleet":{"cross_space":true}}')).toEqual([{ kind: "drop", path: "fleet.max_depth" }]));
  test("drops leaves from a removed section", () => expect(settingsEdits("settings.json", '{"fleet":{"max_depth":2}}', "{}")).toEqual([{ kind: "drop", path: "fleet.max_depth" }]));
  test("treats a list as one leaf", () => expect(settingsEdits("settings.json", '{"l":[1,2]}', '{"l":[1]}')).toEqual([{ kind: "set", path: "l", value: [1] }]));
  test("replaces a value with a section", () => expect(settingsEdits("settings.json", '{"a":1}', '{"a":{"b":2}}')).toEqual([{ kind: "drop", path: "a" }, { kind: "set", path: "a.b", value: 2 }]));
  test("never counts the schema version as an edit", () => expect(settingsEdits("settings.json", null, '{"schemaVersion":1,"a":1}')).toEqual([{ kind: "set", path: "a", value: 1 }]));
  test("rejects invalid base text", () => expect(() => settingsEdits("settings.json", "{", "{}")).toThrow("is not JSON"));
  test("maps edits to registered keys", () => {
    expect(editedKey("fleet.max_agents_per_space.api")).toBe("fleet.max_agents_per_space");
    expect(editedKey("hosts.lab.dest")).toBe("hosts");
    expect(editedKeys([{ kind: "set", path: "fleet.max_agents_per_space.a", value: 1 }, { kind: "set", path: "fleet.max_agents_per_space.b", value: 2 }])).toEqual(["fleet.max_agents_per_space"]);
  });
});
