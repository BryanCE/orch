import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { fileSettingsManager } from "../../../src/settings/manager.ts";
import { automaticSettingsRepair } from "../../../src/settings/auto-repair.ts";

const given = process.argv[2];
if (typeof given !== "string") throw new Error("the parity script takes the directory to work in as its argument");
const work = join(given, "ts");
rmSync(work, { recursive: true, force: true });
mkdirSync(work, { recursive: true });

/** The automatic repair of a settings file holding `text`: what it would change and the file after it runs, or null. */
function repairOf(text: string | null): { changes: readonly string[]; after: unknown } | null {
  rmSync(join(work, "settings.json"), { force: true });
  if (text !== null) writeFileSync(join(work, "settings.json"), text);
  const manager = fileSettingsManager(orchDirAt(work));
  const repair = automaticSettingsRepair(manager);
  if (repair === null) return null;
  repair.apply();
  const after = manager.text();
  return { changes: repair.changes, after: after === null ? null : JSON.parse(after) };
}

printCalls([
  call("AutomaticSettingsRepair", repairOf, null),
  call("AutomaticSettingsRepair", repairOf, '{"schemaVersion":1,"runtime":"node"}'),
  call("AutomaticSettingsRepair", repairOf, "{"),
  call("AutomaticSettingsRepair", repairOf, '{"schemaVersion":1,"runtime":"node","defualts":{}}'),
  call("AutomaticSettingsRepair", repairOf, '{"schemaVersion":1,"runtime":"bogus"}'),
  call("AutomaticSettingsRepair", repairOf, '{"schemaVersion":1,"runtime":"node","futureKey":"x"}'),
]);
