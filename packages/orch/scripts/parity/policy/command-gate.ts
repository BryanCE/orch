import { call, printCalls } from "../calls.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { COMMAND_PATTERN_MESSAGE, HELD_LOCKS_ENV, gatedPatterns, heldPatterns, isCommandPattern, lockedCommandLine, matchedPatterns, wholeCommandMatch } from "../../../src/policy/command-gate.ts";
const calls = [];
calls.push(call("heldLocksEnv", () => HELD_LOCKS_ENV));
calls.push(call("commandPatternMessage", () => COMMAND_PATTERN_MESSAGE));
for (const command of ["bun test", "bun test --watch", "echo x; ssh host", "'/usr/bin/ssh' host", "x bun test", "", "bun  test >out"]) {
  calls.push(call("wholeCommandMatch", wholeCommandMatch, command, ["bun test", "ssh"]));
  calls.push(call("matchedPatterns", matchedPatterns, command, ["bun test", "ssh", "", "foo bar"]));
}
for (const pattern of ["bun test", "ssh host", "hello world *", "<file>", "a,b"]) calls.push(call("isCommandPattern", isCommandPattern, pattern));
for (const command of ["echo bun test", "orch lock -- bun test", "orch lock -- bun test\n", "orch-go lock -- bun test", "orch-golock -- bun test", "bun test"]) calls.push(call("lockedCommandLine", lockedCommandLine, command, ["bun test"]));
const settings = { ...SETTINGS_DEFAULTS, locked_commands: { ...SETTINGS_DEFAULTS.locked_commands, commands: ["locked"] }, gated_commands: ["gated"], denied_commands: { ...SETTINGS_DEFAULTS.denied_commands, commands: ["denied"] } };
calls.push(call("gatedPatterns", gatedPatterns, settings));
process.env.ORCH_HELD_LOCKS = "a\n\nb\n";
calls.push(call("heldPatterns", heldPatterns, process.env));
printCalls(calls);
