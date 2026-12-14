import { call, printCalls } from "../calls.ts";
import {
  commandSpec,
  firstPositional,
  parseCommand,
  parseCommandJson,
  parseCommandWithoutPositionals,
  twoWords,
} from "../../../src/commands/registry.ts";
import type { Invocation } from "../../../src/cli/spec.ts";

function invocationView(invocation: Invocation) {
  return {
    command: invocation.command,
    path: invocation.path,
    positional: invocation.positional,
    undeclared: invocation.undeclared,
  };
}

function parsed(name: string, args: readonly string[]) {
  return invocationView(parseCommand(name, args));
}

function parsedJson(name: string, args: readonly string[]) {
  const result = parseCommandJson(name, args);
  return { invocation: invocationView(result.invocation), json: result.json };
}

const noPositionalsCases: readonly (readonly [string, readonly string[]])[] = [
  ["models", ["--json"]],
  ["keys", ["agent", "--json"]],
  ["tile", ["tab", "name"]],
  ["missing", []],
  ["keys", ["--not-a-flag"]],
];
const commandCases: readonly (readonly [string, readonly string[]])[] = [
  ["keys", ["agent", "--json"]],
  ["tile", ["tab", "name"]],
  ["status", []],
  ["missing", []],
  ["keys", ["--bogus"]],
];
const jsonCases: readonly (readonly [string, readonly string[]])[] = [
  ["keys", ["agent", "--json"]],
  ["tile", ["tab", "name"]],
  ["status", []],
  ["missing", []],
];

const firstInvocation = parseCommand("tile", ["alpha", "beta"]);
const singleInvocation = parseCommand("keys", ["agent"]);
const emptyInvocation = parseCommand("keys", []);
const emptyWordInvocation = parseCommand("keys", [""]);
const unicodeInvocation = parseCommand("tile", ["模型", "成员"]);

printCalls([
  ...["status", "new", "-V", "missing", "模型"].map((word) => call("commandSpec", commandSpec, word)),
  ...noPositionalsCases.map(([name, args]) => call("parseCommandWithoutPositionals", (command: string, argv: readonly string[]) => {
    const invocation = parseCommandWithoutPositionals(command, argv);
    return invocationView(invocation);
  }, name, args)),
  ...commandCases.map(([name, args]) => call("parseCommand", parsed, name, args)),
  ...jsonCases.map(([name, args]) => call("parseCommandJson", parsedJson, name, args)),
  call("twoWords", twoWords, firstInvocation),
  call("twoWords", twoWords, singleInvocation),
  call("twoWords", twoWords, emptyInvocation),
  call("twoWords", twoWords, emptyWordInvocation),
  call("twoWords", twoWords, unicodeInvocation),
  call("firstPositional", firstPositional, firstInvocation),
  call("firstPositional", firstPositional, emptyInvocation),
  call("firstPositional", firstPositional, emptyWordInvocation),
  call("firstPositional", firstPositional, unicodeInvocation),
]);
