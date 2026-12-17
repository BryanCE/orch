import { describe, expect, test } from "bun:test";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { installedBinaryVersion } from "../src/adapters/claude-version.ts";

describe("an installed binary's version", () => {
  test("is the version its --version prints, asked once while the file stays the same", () => {
    const directory = mkdtempSync(join(tmpdir(), "orch-claude-version-"));
    const originalPath = process.env.PATH;
    const binary = `orch-claude-version-${Date.now()}`;
    const file = join(directory, process.platform === "win32" ? `${binary}.CMD` : binary);
    writeFileSync(file, process.platform === "win32" ? "@echo off\r\n" : "#!/bin/sh\n");
    process.env.PATH = directory;
    const asked: { file: string; timeoutMs: number }[] = [];
    const run = (askedFile: string, timeoutMs: number): string => { asked.push({ file: askedFile, timeoutMs }); return "9.8.7 (Some Tool)\n"; };
    try {
      expect(installedBinaryVersion(binary, 40, (name) => process.env[name], run)).toBe("9.8.7");
      expect(installedBinaryVersion(binary, 40, (name) => process.env[name], run)).toBe("9.8.7");
      expect(asked).toHaveLength(1);
      expect(asked[0]?.timeoutMs).toBe(40);
    } finally {
      process.env.PATH = originalPath;
      rmSync(directory, { recursive: true, force: true });
    }
  });

  test("is null for a binary that is not on PATH, which is never run", () => {
    const run = (): string => { throw new Error("must not run"); };
    expect(installedBinaryVersion("orch-no-such-binary", 40, (name) => process.env[name], run)).toBeNull();
  });

  test("is null when the binary fails or prints no version", () => {
    expect(installedBinaryVersion("ls", 40, (name) => process.env[name], () => { throw new Error("exit 1"); })).toBeNull();
    expect(installedBinaryVersion("cat", 40, (name) => process.env[name], () => "no number here")).toBeNull();
  });
});
