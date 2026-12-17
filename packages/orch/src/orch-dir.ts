import { join } from "node:path";
import { homeDir } from "./shared/home.ts";
import type { OrchDir } from "./types/core.ts";
import { ORCH_HOME } from "./protocol/discovery.ts";

/** An orch dir is a non-empty path. */
function isOrchDir(path: string): path is OrchDir {
  return path !== "";
}

/** The one place a path becomes an orch dir. Called where a path crosses in from outside
 *  the type system: the ORCH_DIR env read below, a test's temp dir, a CLI flag. */
export function orchDirAt(path: string): OrchDir {
  if (!isOrchDir(path)) throw new Error("An orch dir is a non-empty path.");
  return path;
}

/** The ONE read of ORCH_DIR. Every other module receives the directory as a value. */
export function envOrchDir(getenv: (name: string) => string | undefined): OrchDir {
  return orchDirAt(getenv(ORCH_HOME.env) ?? join(homeDir(getenv), ORCH_HOME.directory));
}
