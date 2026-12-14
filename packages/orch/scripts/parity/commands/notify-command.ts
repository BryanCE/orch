import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdNotify } from "../../../src/commands/events.ts";
import { settingsFixtureText } from "../../../test/helpers/settings.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["test"], answers: { "notify-test": { results: [{ sink: "desktop", ok: true }] } } },
  { args: ["test", "--json"], answers: { "notify-test": { results: [{ sink: "desktop", ok: true }] } } },
  { args: ["test"], answers: {} },
  { args: ["test", "--unknown"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => {
    services.settings.update(() => settingsFixtureText({ notify: [{ id: "desktop" }] }));
    return cmdNotify(services, [...item.args]);
  });
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdNotify", args: [item.args, index], result });
}
printCalls(calls);
