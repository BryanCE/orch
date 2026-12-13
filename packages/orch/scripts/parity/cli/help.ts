import { mapSynopsis, renderMap, renderTopic } from "../../../src/cli/help.ts";
import type { CommandSpec, FlagSpec } from "../../../src/protocol/cli.ts";
import { call, printCalls } from "../calls.ts";
const flags: readonly FlagSpec[] = [{ name: "--yes", aliases: ["-y", "--yeah"], arity: "none", help: "confirm" }, { name: "--file", arity: "many", placeholder: "<path>", help: "input" }];
const child: CommandSpec = { name: "add", summary: "add one", flags: [] };
const command: CommandSpec = { name: "run", section: "dispatch", summary: "run the task", flags, subcommands: [child] };
const calls = [call("mapSynopsis", mapSynopsis, command), call("renderMap", renderMap, [command]), call("renderTopic", renderTopic, command, { text: "Doctrine." }, flags), call("renderTopic", renderTopic, command, { missing: "help/run.md" }, [])];
printCalls(calls);
