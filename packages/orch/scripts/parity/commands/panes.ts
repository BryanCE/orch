import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdPane, cmdKeys, cmdPeek, cmdTab, cmdFocus, cmdZoom, cmdMove } from "../../../src/commands/panes.ts";
import type { Services } from "../../../src/types/services.ts";

interface Command { fn: string; args: string[]; run: (services: Services, args: string[]) => Promise<void> }
const commands: Command[] = [
  { fn: "cmdPane", args: [], run: cmdPane },
  { fn: "cmdPane", args: ["list", "extra"], run: cmdPane },
  { fn: "cmdPane", args: ["list", "--unknown"], run: cmdPane },
  { fn: "cmdKeys", args: [], run: cmdKeys },
  { fn: "cmdKeys", args: ["target"], run: cmdKeys },
  { fn: "cmdKeys", args: ["target", "--unknown"], run: cmdKeys },
  { fn: "cmdPeek", args: [], run: cmdPeek },
  { fn: "cmdPeek", args: ["target", "--unknown"], run: cmdPeek },
  { fn: "cmdTab", args: [], run: cmdTab },
  { fn: "cmdTab", args: ["rename", "target"], run: cmdTab },
  { fn: "cmdTab", args: ["close"], run: cmdTab },
  { fn: "cmdTab", args: ["unknown"], run: cmdTab },
  { fn: "cmdTab", args: ["list", "--unknown"], run: cmdTab },
  { fn: "cmdFocus", args: [], run: cmdFocus },
  { fn: "cmdFocus", args: ["target", "--unknown"], run: cmdFocus },
  { fn: "cmdZoom", args: [], run: cmdZoom },
  { fn: "cmdZoom", args: ["target", "--zoom", "--no-zoom"], run: cmdZoom },
  { fn: "cmdZoom", args: ["target", "--unknown"], run: cmdZoom },
  { fn: "cmdMove", args: [], run: cmdMove },
  { fn: "cmdMove", args: ["target"], run: cmdMove },
  { fn: "cmdMove", args: ["target", "--tab", "tab", "--split", "diagonal"], run: cmdMove },
  { fn: "cmdMove", args: ["target", "--unknown"], run: cmdMove },
];
const calls: ParityCall[] = [];
for (const [index, item] of commands.entries()) {
  const run = await againstFake({}, async (services) => item.run(services, item.args));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: item.fn, args: [item.args, index], result });
}
printCalls(calls);
