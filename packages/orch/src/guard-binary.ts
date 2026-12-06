// orch-guard ships inside orch: the build puts one binary per platform in dist/guard/, and both
// orchd and the CLI run the one built for this machine.
import { join } from "node:path";
import { packageRoot } from "./util.ts";

/** The orch-guard orch ships for this machine's platform. */
export function guardBinary(): string {
  const suffix = process.platform === "win32" ? ".exe" : "";
  return join(packageRoot(), "dist", "guard", `orch-guard-${process.platform}-${process.arch}${suffix}`);
}
