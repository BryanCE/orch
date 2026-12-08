import { describe, expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const TEST_DIR = import.meta.dir;
const HELPER = join(TEST_DIR, "helpers", "agent.ts");
const BARE_TERMINAL = /\{\s*launch:\s*null,\s*session:\s*null,\s*pid:\s*process\.pid\s*\}/;

function testSources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true, recursive: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith(".ts"))
    .map((entry) => join(entry.parentPath, entry.name));
}

describe("the human in a test", () => {
  // The terminal is the human only where its operator row exists. One builder, beside
  // `operatorCaller`, keeps a test from acting as the human without the row.
  test("only the agent helper builds the terminal credential", () => {
    const builders = testSources(TEST_DIR).filter((file) => file !== HELPER && BARE_TERMINAL.test(readFileSync(file, "utf8")));
    expect(builders).toEqual([]);
  });
});
