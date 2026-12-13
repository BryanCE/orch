import { parseInvocation } from "../../../src/cli/parse.ts";
import type { CommandSpec, FlagSpec } from "../../../src/protocol/cli.ts";
import { call, printCalls } from "../calls.ts";
const flags: readonly FlagSpec[] = [
 { name: "--yes", aliases: ["-y"], arity: "none", help: "yes" }, { name: "--name", arity: "one", placeholder: "<name>", help: "name" },
 { name: "--file", arity: "many", placeholder: "<path>", help: "file" },
];
const command: CommandSpec = { name: "run", summary: "run", flags, subcommands: [{ name: "child", summary: "child", flags: [{ name: "--child", arity: "none", help: "child" }] }] };
const open: CommandSpec = { name: "plugin", summary: "plugin", flags: [], openFlags: true };
const args = [["-y", "--name", "Ada", "--file=a", "--file", "b", "target"], ["child", "--child"], ["--name"], ["--unknown"], ["--name", "x", "--name", "y"], ["--"], ["--help"], ["--name=x"]] as const;
printCalls([...args.map((argv) => call("parseInvocation", parseInvocation, command, argv, [])), ...[["--foo=bar"], ["--foo", "value"], ["--bare"]].map((argv) => call("parseInvocation", parseInvocation, open, argv, []))]);
