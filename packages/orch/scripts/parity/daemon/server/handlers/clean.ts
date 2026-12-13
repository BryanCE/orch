import { call, printCalls } from "../../../calls.ts";
import { cleanStore, liveWorktreeOwner } from "../../../../../src/daemon/server/handlers/clean.ts";
import { closeAllStores, orm } from "../../../../../src/store/connection.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { SETTINGS_DEFAULTS } from "../../../../../src/settings/schema.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import type { Logger } from "../../../../../src/types/core.ts";

const [directoryArg] = process.argv.slice(2);
if (directoryArg === undefined) throw new Error("usage: bun clean.ts <orch-dir>");
const directory = orchDirAt(directoryArg);
const logger: Logger = {
  setLevel: () => undefined,
  error: () => undefined,
  warn: () => undefined,
  info: () => undefined,
  debug: () => undefined,
  trace: () => undefined,
  forCorrelation: () => logger,
  forAgent: () => logger,
};
const base = { crossSpace: false, steal: false, worktreesIn: null };
const plainParams = { ...base, all: false } satisfies ParamsOf<"clean">;
const allParams = { ...base, all: true } satisfies ParamsOf<"clean">;

orm(directory);
try {
  printCalls([
    call("liveWorktreeOwner", liveWorktreeOwner, "/repo/agent", ["/repo/agent"]),
    call("liveWorktreeOwner", liveWorktreeOwner, "/repo/agent", ["/repo/other"]),
    call("liveWorktreeOwner", liveWorktreeOwner, "/repo/agent", ["/repo/agent/../agent"]),
    call("cleanStore", cleanStore, directory, SETTINGS_DEFAULTS.worktrees, logger, plainParams),
    call("cleanStore", cleanStore, directory, SETTINGS_DEFAULTS.worktrees, logger, allParams),
  ]);
} finally {
  closeAllStores();
}
