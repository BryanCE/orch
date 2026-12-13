import { flagUsage, synopsis, unnamedFlags, usageLine, usageError } from "../../../src/cli/usage.ts";
import type { CommandSpec, FlagSpec } from "../../../src/protocol/cli.ts";
import { call, printCalls } from "../calls.ts";
const flags: readonly FlagSpec[] = [{ name: "--json", arity: "none", help: "json" }, { name: "--file", arity: "many", placeholder: "<path>", help: "file" }, { name: "--all", arity: "none", help: "all" }];
const spec: CommandSpec = { name: "list", args: "<target>... | --all", summary: "list", flags };
const calls = [
 ...flags.map((flag) => call("flagUsage", flagUsage, flag)),
 call("synopsis", synopsis, spec, ["agents", "list"]), call("unnamedFlags", unnamedFlags, spec), call("usageLine", usageLine, spec, ["agents", "list"]),
 call("usageError", (command: CommandSpec, path: readonly string[], reason?: string) => usageError({ command, path }, reason).message, spec, ["agents", "list"]),
 call("usageError", (command: CommandSpec, path: readonly string[], reason?: string) => usageError({ command, path }, reason).message, spec, ["agents", "list"], "bad input"),
];
printCalls(calls);
