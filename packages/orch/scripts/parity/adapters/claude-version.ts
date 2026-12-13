import { call, printCalls } from "../calls.ts";
import { installedBinaryVersion } from "../../../src/adapters/claude-version.ts";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
const dir = fs.mkdtempSync(path.join(os.tmpdir(), "orch-claude-version-"));
const binary = path.join(dir, "claude");
fs.writeFileSync(binary, "fake");
const originalPath = process.env.PATH;
process.env.PATH = dir;
try {
  printCalls([
    call("InstalledBinaryVersion", (bin: string, timeout: number) => installedBinaryVersion(bin, timeout, () => "Claude Code 2.3.4"), "claude", 25),
    call("InstalledBinaryVersion", (bin: string, timeout: number) => installedBinaryVersion(bin, timeout, () => ""), "missing", 25),
  ]);
} finally {
  if (originalPath === undefined) delete process.env.PATH; else process.env.PATH = originalPath;
  fs.rmSync(dir, { recursive: true, force: true });
}
