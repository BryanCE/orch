// parity: live
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { call, printCalls } from "../../../calls.ts";
import { checkRuntime, shebangRuntime } from "../../../../../src/daemon/server/doctor/runtime.ts";
import { settingsFixtureValue } from "../../../../../test/helpers/settings.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";

const dir = fs.mkdtempSync(path.join(os.tmpdir(), "orch-runtime-parity-"));
const files = [
  "#!/usr/bin/env node\n",
  "#!/usr/local/bin/deno\n",
  "#!/usr/bin/env nodemon\n",
  "plain source\n",
].map((contents, index) => {
  const file = path.join(dir, `case-${index}`);
  fs.writeFileSync(file, contents);
  return file;
});
const settings: OrchSettings = settingsFixtureValue();
interface ObservationCase {
  running: "node" | "deno" | "bun";
  resolved: string | null;
  entrypoint: { path: string; runtime: "node" | "deno" | "bun" | null } | null;
}
const observed: ObservationCase = {
  running: "bun",
  resolved: null,
  entrypoint: { path: "/usr/local/bin/orch", runtime: "bun" },
};
const runCheck = (value: OrchSettings, state: typeof observed) => checkRuntime(value, {
  running: state.running,
  resolve: (bin) => bin === "node" ? state.resolved : null,
  entrypoint: () => state.entrypoint,
});

printCalls([
  ...files.map((file) => call("shebangRuntime", shebangRuntime, file)),
  call("checkRuntime", runCheck, settings, observed),
  call("checkRuntime", runCheck, settings, { ...observed, resolved: "/usr/bin/node", entrypoint: null }),
]);
