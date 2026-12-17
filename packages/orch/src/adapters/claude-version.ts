// The installed Claude Code's version, read once per installed binary: the answer is kept until
// the file `claude` resolves to changes, which an update does.
import { execFileSync } from "node:child_process";
import { realpathSync, statSync } from "node:fs";
import { binaryPath } from "../util.ts";
import { extractVersion } from "../shared/versions.ts";
import type { Machine } from "../machine.ts";

/** Run the binary and give what it prints. */
export type VersionCommand = (file: string, timeoutMs: number) => string;

const runVersion: VersionCommand = (file, timeoutMs) => execFileSync(file, ["--version"], { timeout: timeoutMs, encoding: "utf8" });

let held: { readonly stamp: string; readonly version: string | null } | undefined;

/** Which file the binary is and when it last changed, or null when it is not on PATH. */
function binaryStamp(bin: string, getenv: Machine["getenv"]): { readonly file: string; readonly stamp: string } | null {
  const found = binaryPath(bin, getenv);
  if (found === null) return null;
  try {
    const file = realpathSync(found);
    return { file, stamp: `${file}:${String(statSync(file).mtimeMs)}` };
  } catch {
    return null;
  }
}

/** The version `bin --version` prints, or null when the binary is absent or prints none. */
export function installedBinaryVersion(bin: string, timeoutMs: number, getenv: Machine["getenv"], run: VersionCommand = runVersion): string | null {
  const binary = binaryStamp(bin, getenv);
  if (binary === null) return null;
  if (held?.stamp === binary.stamp) return held.version;
  let version: string | null;
  try {
    version = extractVersion(run(binary.file, timeoutMs));
  } catch {
    version = null;
  }
  held = { stamp: binary.stamp, version };
  return version;
}
