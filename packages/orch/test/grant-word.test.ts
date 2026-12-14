import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { isAnyFile, sourceFilesUnder } from "./helpers/sources.ts";

/** "Grant" has one meaning: the human approves one exact action for an agent. A standing
 *  permission is "allow"; a lease, a lock or a runtime flag is never a grant. A new file that says grant
 *  joins this list only when it means the human's approval. */
const GRANT_SYSTEM = new Set([
  "help/grant.md", "help/host.md",
  "skills/orch/SKILL.md", "skills/orch-council/SKILL.md",
  "src/commands/grant.ts", "src/commands/index.ts", "src/commands/registry.ts", "src/commands/settings.ts", "src/commands/signer.ts",
  "src/daemon/client/wire.ts", "src/protocol/enums.ts", "src/protocol/methods.ts", "src/protocol/route-table.ts", "src/protocol/routes.ts", "src/protocol/shapes/grants.ts",
  "src/daemon/server/doctor/grant-signing.ts", "src/daemon/server/doctor/presence.ts", "src/daemon/server/doctor/runner.ts",
  "src/daemon/server/handlers/grant-linked.ts", "src/daemon/server/handlers/grant-signer.ts", "src/daemon/server/handlers/grant.ts", "src/daemon/server/handlers/lifecycle.ts", "src/daemon/server/handlers/settings.ts", "src/daemon/server/handlers/table.ts", "src/daemon/server/handlers/tool-gate.ts",
  "src/daemon/server/home.ts", "src/daemon/server/spawn/admission.ts", "src/daemon/server/spawn/index.ts", "src/daemon/server/spawn/placement.ts", "src/daemon/server/spawn/viewers.ts",
  "src/db/schema.ts", "src/policy/agent-settings.ts", "src/policy/grant-sentence.ts", "src/presence/store.ts",
  "src/settings/help.ts", "src/settings/read.ts", "src/settings/registry.ts", "src/settings/schema.ts",
  "src/settings/shell/signer-row.ts", "src/settings/shell/signer.ts", "src/settings/shell/state.ts",
  "src/store/grant-rows.ts", "src/types/command.ts", "src/types/grants.ts", "src/types/settings.ts", "src/types/store.ts",
]);

/** Windows' own `icacls /grant` flag: a word of that tool's command line, not orch's. */
const ICACLS_GRANT = /icacls[^\n]*\/grant/g;

const root = join(import.meta.dir, "..");

describe("grant means the human's approval of one action", () => {
  test("only the grant system says grant or revoke", () => {
    const offenders = ["src", "extensions", "help", "skills"]
      .flatMap((directory) => sourceFilesUnder(root, directory, isAnyFile))
      .filter((file) => !file.startsWith("src/grants/") && !GRANT_SYSTEM.has(file))
      .filter((file) => /grant|revoke/i.test(readFileSync(join(root, file), "utf8").replace(ICACLS_GRANT, "")));
    expect(offenders).toEqual([]);
  });
});
