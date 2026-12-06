#!/usr/bin/env bun
/**
 * Writes the facts the laws in laws/ hold orch's code to, read from the code itself.
 *
 * - laws/Facts.bend: the rule facts, read off the source text and constants.
 * - laws/<topic>Facts.bend: one per entry in TOPICS, from scripts/laws/topics/. Each runs orch's own
 *   functions and views over their whole input domain, in a temp store it deletes after.
 *
 * `bun run laws` writes these, then checks laws/PROOF.bend. Named topics (`facts.ts tasks`) write
 * only theirs, so one topic is checked while another is half written:
 * `bun scripts/laws/facts.ts tasks && bend laws/TasksProof.bend --verdict`.
 */
import { writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { PRESENCE_SCHEMA } from "../../src/presence/schema.ts";
import { SETTINGS_SCHEMA } from "../../src/settings/schema.ts";
import { bendDef, bendNat, factsFileText, type FactsFile } from "./bend.ts";
import { sourceFacts } from "./source.ts";
import { facts as agentStatesFacts } from "./topics/agent-states.ts";
import { facts as callersFacts } from "./topics/callers.ts";
import { facts as closeFacts } from "./topics/close.ts";
import { facts as grantsFacts } from "./topics/grants.ts";
import { facts as guardSettingsFacts } from "./topics/guard-settings.ts";
import { facts as orphansFacts } from "./topics/orphans.ts";
import { facts as signedGrantsFacts } from "./topics/signed-grants.ts";
import { facts as signerFacts } from "./topics/signer.ts";
import { facts as tasksFacts } from "./topics/tasks.ts";
import { facts as thinkingFacts } from "./topics/thinking.ts";

const packageRoot = resolve(import.meta.dirname, "..", "..");
const lawsDir = join(packageRoot, "laws");

/** Every topic, by the name `facts.ts <topic>` takes. A topic module exports `facts()`. */
const TOPICS: Readonly<Record<string, () => FactsFile>> = {
  "agent-states": agentStatesFacts,
  callers: callersFacts,
  close: closeFacts,
  grants: grantsFacts,
  "guard-settings": guardSettingsFacts,
  orphans: orphansFacts,
  "signed-grants": signedGrantsFacts,
  signer: signerFacts,
  tasks: tasksFacts,
  thinking: thinkingFacts,
};

writeFileSync(join(lawsDir, "Facts.bend"), factsFileText([], [
  ...sourceFacts(packageRoot),
  bendDef("Rule 14: SETTINGS_SCHEMA in src/settings/schema.ts.", "settings_schema", "Nat", `  ${bendNat(SETTINGS_SCHEMA)}`),
  bendDef("Rule 14: PRESENCE_SCHEMA in src/presence/schema.ts.", "presence_schema", "Nat", `  ${bendNat(PRESENCE_SCHEMA)}`),
]));

/** The topics named on the command line, or every topic. */
function chosenTopics(named: readonly string[]): (() => FactsFile)[] {
  if (named.length === 0) return Object.values(TOPICS);
  return named.map((name) => {
    const facts = TOPICS[name];
    if (facts === undefined) throw new Error(`no topic ${name}: one of ${Object.keys(TOPICS).join(", ")}`);
    return facts;
  });
}

for (const facts of chosenTopics(process.argv.slice(2))) {
  const { topic, defs, imports = [] } = facts();
  writeFileSync(join(lawsDir, `${topic}Facts.bend`), factsFileText([`import ./${topic}.bend as ${topic}`, ...imports], defs));
}
