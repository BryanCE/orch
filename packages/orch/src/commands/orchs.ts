// Leading orchs reaching each other: `orch orchs` lists them, `orch message` talks to one.
import { basename, resolve } from "node:path";
import { callerCredential } from "../identity/credential.ts";
import { renderTable } from "../table.ts";
import { readRpc } from "./daemon.ts";
import { parseCommand } from "./registry.ts";
import { die } from "./target.ts";
import { usageError } from "../cli/usage.ts";
import type { Invocation } from "../cli/spec.ts";
import type { PeerOrch } from "../protocol/shapes/machine.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { Services } from "../types/services.ts";

const COLUMNS = ["NAME", "HARNESS", "SPACE", "HOST", "PROJECT"];
const NO_ORCHS = "No leading orch you are paired with is live.";

export function readOrchs(services: Services): Promise<PeerOrch[]> {
  return readRpc(services, "orchs", { caller: callerCredential(services.machine.getenv) }).then((answer) => answer.orchs);
}

function orchRow(orch: PeerOrch): string[] {
  return [orch.label === null ? orch.name : `${orch.name} (${orch.label})`, orch.harness, orch.space ?? "-", orch.host, orch.project];
}

const PAIR_METHODS = { pair: "orch-pair", unpair: "orch-unpair" } as const;
const PAIR_DONE = { pair: "Paired", unpair: "Unpaired" } as const;

function isPairVerb(name: string): name is keyof typeof PAIR_METHODS {
  return Object.hasOwn(PAIR_METHODS, name);
}

/** `orch orchs pair|unpair <orch> <orch>`: the human names two leading orchs, and orchd records or ends their pair. */
async function changePair(services: Services, verb: keyof typeof PAIR_METHODS, invocation: Invocation): Promise<void> {
  const [first, second] = invocation.positional;
  if (first === undefined || second === undefined || invocation.positional.length > 2) throw usageError(invocation);
  const orchs = await readOrchs(services);
  const one = onlyOrch(orchs, first);
  const other = onlyOrch(orchs, second);
  await readRpc(services, PAIR_METHODS[verb], { caller: callerCredential(services.machine.getenv), orchs: [one.id, other.id] });
  process.stdout.write(`${PAIR_DONE[verb]} ${one.name} and ${other.name}.\n`);
}

export async function cmdOrchs(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("orchs", args);
  const verb = invocation.command.name;
  if (isPairVerb(verb)) return changePair(services, verb, invocation);
  const json = invocation.flags.has("--json");
  const orchs = await readOrchs(services);
  if (json) {
    const output: ResultOf<"orchs"> = { orchs };
    process.stdout.write(`${JSON.stringify(output)}\n`);
  }
  else if (orchs.length === 0) process.stdout.write(`${NO_ORCHS}\n`);
  else process.stdout.write(`${renderTable(COLUMNS, orchs.map(orchRow), [])}\n`);
}

function namesOrch(orch: PeerOrch, target: string): boolean {
  return orch.id === target || orch.name === target || orch.label === target;
}

function worksIn(orch: PeerOrch, target: string): boolean {
  const path = resolve(target);
  return [orch.project, orch.cwd].some((place) => place === target || place === path || basename(place) === target);
}

/** The orchs a target names: by id, name or label first, else by the project or directory it works in. */
export function matchOrchs(orchs: readonly PeerOrch[], target: string): PeerOrch[] {
  const named = orchs.filter((orch) => namesOrch(orch, target));
  return named.length > 0 ? named : orchs.filter((orch) => worksIn(orch, target));
}

function candidateLines(orchs: readonly PeerOrch[]): string {
  return orchs.map((orch) => `  ${orch.name} in ${orch.project}`).join("\n");
}

function onlyOrch(orchs: readonly PeerOrch[], target: string): PeerOrch {
  const matches = matchOrchs(orchs, target);
  const [match] = matches;
  if (matches.length === 1 && match !== undefined) return match;
  if (matches.length > 1) die(`${target} names several leading orchs. Name one:\n${candidateLines(matches)}`);
  if (orchs.length === 0) die(NO_ORCHS);
  die(`No leading orch you may reach matches ${target}. Live orchs:\n${candidateLines(orchs)}`);
}
