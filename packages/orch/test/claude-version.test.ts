import { describe, expect, test } from "bun:test";
import { installedBinaryVersion } from "../src/adapters/claude-version.ts";

describe("an installed binary's version", () => {
  test("is the version its --version prints, asked once while the file stays the same", () => {
    const asked: { file: string; timeoutMs: number }[] = [];
    const run = (file: string, timeoutMs: number): string => { asked.push({ file, timeoutMs }); return "9.8.7 (Some Tool)\n"; };
    expect(installedBinaryVersion("sh", 40, run)).toBe("9.8.7");
    expect(installedBinaryVersion("sh", 40, run)).toBe("9.8.7");
    expect(asked).toHaveLength(1);
    expect(asked[0]?.timeoutMs).toBe(40);
  });

  test("is null for a binary that is not on PATH, which is never run", () => {
    const run = (): string => { throw new Error("must not run"); };
    expect(installedBinaryVersion("orch-no-such-binary", 40, run)).toBeNull();
  });

  test("is null when the binary fails or prints no version", () => {
    expect(installedBinaryVersion("ls", 40, () => { throw new Error("exit 1"); })).toBeNull();
    expect(installedBinaryVersion("cat", 40, () => "no number here")).toBeNull();
  });
});
