// parity: live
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
for (const command of ['echo "remember to run bun test"', "grep -r \"bunx tsc\" docs/", "cat > s.sh <<'EOF'\nbun test\nEOF\n", "bun test && x", "true | bun test", 'echo "$(bun test)"', "echo $(bunx tsc)", "sudo env FOO=1 bun test", "FOO=1 bun test", "env bun test packages/orch/test/a.test.ts", "bun testing", "echo bun test", "bunx tsc --noEmit", "bun test 2>&1 | tail -20", "# bun test", "timeout 60 bun test", "powershell.exe -Command \"cd x; bun test a.ts\"", "(bun test)", "a\\ b bun test", "C:\\tools\\bun test", "echo `bun test`", 'echo "x $(bun test)"', 'bash -c "bun test"', "sh -c 'cd a && bun test'", 'cmd /c "bun test"', "wsl -e bun test", "sudo -u x env FOO=1 timeout 60 bun test", "nice -n 10 bun test", "if bun test; then echo ok; fi", "find . -name x | xargs -n 1 bun test", "echo 'bash -c \"bun test\"'", 'git commit -m "bun test passes"', "orch lock -- 'bun test a.ts'", "/x/dist/bin/orch.js lock -- 'cd a && bunx tsc'", "orch-go lock -- bun test", "orch locked -- 'bun test'", "orch lock 'bun test'"]) {
  calls.push(call("matchedPatterns", matchedPatterns, command, ["bun test", "bunx tsc"]));
}
for (const pattern of ["bun test", "ssh host", "hello world *", "<file>", "a,b"]) calls.push(call("isCommandPattern", isCommandPattern, pattern));
for (const command of ["echo bun test", "orch lock -- bun test", "orch lock -- bun test\n", "orch-go lock -- bun test", "orch-golock -- bun test", "bun test"]) calls.push(call("lockedCommandLine", lockedCommandLine, command, ["bun test"]));
const settings = { ...SETTINGS_DEFAULTS, locked_commands: { ...SETTINGS_DEFAULTS.locked_commands, commands: ["locked"] }, gated_commands: ["gated"], denied_commands: { ...SETTINGS_DEFAULTS.denied_commands, commands: ["denied"] } };
calls.push(call("gatedPatterns", gatedPatterns, settings));
process.env.ORCH_HELD_LOCKS = "a\n\nb\n";
calls.push(call("heldPatterns", heldPatterns, process.env));
printCalls(calls);
