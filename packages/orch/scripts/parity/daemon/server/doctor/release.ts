import { call, printCalls } from "../../../calls.ts";
import { checkOrchRelease } from "../../../../../src/daemon/server/doctor/release.ts";
import { SETTINGS_DEFAULTS } from "../../../../../src/settings/schema.ts";

const unused = () => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ "dist-tags": { latest: "1.0.0" } }) });
const calls = [
  call("CheckOrchRelease", async (update, fetcher) => await checkOrchRelease(update, fetcher), null, unused),
  call("CheckOrchRelease", async (update, fetcher) => await checkOrchRelease(update, fetcher), { ...SETTINGS_DEFAULTS.update, check: false }, unused),
];
printCalls(await Promise.all(calls.map(async (entry) => ({ ...entry, result: await entry.result }))));
