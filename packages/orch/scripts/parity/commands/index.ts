import { call, printCalls } from "../calls.ts";
import { helpTopic, needsFirstRunSetup } from "../../../src/commands/index.ts";

// Settings are never read for an exempt command, so the thunk returns nothing and no case reads one.
const noSettings = (): null => null;

const exemptCommands = ["host", "setup", "doctor", "settings", "status", "help", "-h", "--help", "version", "-V", "--version"];

const calls = [
  ...["nope", "", "lock", "reload", "restart"].map((word) => call("helpTopic", helpTopic, word)),
  ...exemptCommands.map((cmd) => call("needsFirstRunSetup", needsFirstRunSetup, noSettings, cmd)),
];

printCalls(calls);
