// The Go port ships inside orch: build every command of packages/orch-go into a directory, each named
// `<command>-go` so it sits beside the TypeScript build, and stamped with this package's name and
// version. internal/util/binaries.go finds one Go binary from another by that shared suffix.
import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync, renameSync, rmSync } from "node:fs";
import { join } from "node:path";
import { packageManifest } from "../src/util.ts";

const GO_MODULE = join(import.meta.dirname, "..", "..", "orch-go");
const INSTALL_DIR = join(import.meta.dirname, "..", "dist", "bin");
/** The Go package whose `PackageName` and `PackageVersion` the linker sets. */
const STAMP = "github.com/BryanCE/orch/packages/orch-go/internal/buildstamp";
/** The commands under cmd/ that write generated code and are no part of an install. */
const BUILD_TOOLS: ReadonlySet<string> = new Set(["apigen"]);
const SUFFIX = process.platform === "win32" ? "-go.exe" : "-go";

/** Builds every shipped Go command into out and returns the path of the orch CLI there. */
export function buildGo(out: string, stdio: "inherit" | "pipe" = "inherit"): string {
  const { name, version } = packageManifest();
  const commands = readdirSync(join(GO_MODULE, "cmd"), { withFileTypes: true })
    .filter((entry) => entry.isDirectory() && !BUILD_TOOLS.has(entry.name))
    .map((entry) => entry.name)
    .sort();
  // One `go build` for every command: the module loads once and the commands link in parallel.
  mkdirSync(out, { recursive: true });
  const staged = join(out, ".go-build");
  rmSync(staged, { recursive: true, force: true });
  mkdirSync(staged);
  execFileSync("go", [
    "build",
    "-ldflags", `-X ${STAMP}.PackageName=${name} -X ${STAMP}.PackageVersion=${version}`,
    "-o", staged,
    ...commands.map((command) => `./cmd/${command}`),
  ], { cwd: GO_MODULE, stdio });
  const exe = process.platform === "win32" ? ".exe" : "";
  for (const command of commands) {
    renameSync(join(staged, `${command}${exe}`), join(out, `${command}${SUFFIX}`));
    if (stdio === "inherit") process.stdout.write(`build-go: ${join(out, `${command}${SUFFIX}`)}\n`);
  }
  rmSync(staged, { recursive: true, force: true });
  return join(out, `orch${SUFFIX}`);
}

if (import.meta.main) buildGo(INSTALL_DIR);
