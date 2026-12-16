#!/usr/bin/env python3
"""Marks the agent ids of the TypeScript protocol with AGENT_ID. Each replacement must match exactly once."""
import re
import sys

from paths import HERE, REPO
ROOT = REPO + "/packages/orch/src/protocol/"
IMPORT = 'import { AGENT_ID } from "{}";\n'

EDITS = {
    "shapes/text.ts": [
        ('export function namedId(idDescription: string, nameDescription: string) {\n  return {\n    id: z.string().describe(idDescription),',
         'export function namedId<Id extends z.ZodString>(id: Id, idDescription: string, nameDescription: string) {\n  return {\n    id: id.describe(idDescription),'),
    ],
    "shapes/fleet.ts": [
        ('orchId: z.string().describe("The id of the orch that holds the agent.")', 'orchId: AGENT_ID.describe("The id of the orch that holds the agent.")'),
        ('agentId: z.string().describe("The id of the agent this status belongs to.")', 'agentId: AGENT_ID.describe("The id of the agent this status belongs to.")'),
        ('...namedId("The id of the agent.", "The name of the agent.")', '...namedId(AGENT_ID, "The id of the agent.", "The name of the agent.")'),
        ('spawnedBy: z.string().nullable().describe("The id of the agent that spawned this one, or null when no agent spawned it.")', 'spawnedBy: AGENT_ID.nullable().describe("The id of the agent that spawned this one, or null when no agent spawned it.")'),
        ('rootAgentId: z.string().describe("The id of the root agent this agent descends from.")', 'rootAgentId: AGENT_ID.describe("The id of the root agent this agent descends from.")'),
        ('agentId: z.string().describe("The id of the agent that asked the question.")', 'agentId: AGENT_ID.describe("The id of the agent that asked the question.")'),
        ('spawnedBy: z.string().nullable().describe("The id of the agent that spawned the peer, or null when none.")', 'spawnedBy: AGENT_ID.nullable().describe("The id of the agent that spawned the peer, or null when none.")'),
        ('id: z.string().describe("The id of the agent."),', 'id: AGENT_ID.describe("The id of the agent."),'),
        ('...namedId("The id of the space.", "The name of the space.")', '...namedId(z.string(), "The id of the space.", "The name of the space.")'),
        ('...namedId("The id of the unleased agent.", "The name of the unleased agent.")', '...namedId(AGENT_ID, "The id of the unleased agent.", "The name of the unleased agent.")'),
        ('agentId: z.string().nullable().optional().describe("The id of the agent, or null when the row has none.")', 'agentId: AGENT_ID.nullable().optional().describe("The id of the agent, or null when the row has none.")'),
        ('spawnedBy: z.string().nullable().describe("The id of the agent that spawned this one, or null when none.")', 'spawnedBy: AGENT_ID.nullable().describe("The id of the agent that spawned this one, or null when none.")'),
        ('rootAgentId: z.string().nullable().optional().describe("The id of the root agent this agent descends from, or null when unknown.")', 'rootAgentId: AGENT_ID.nullable().optional().describe("The id of the root agent this agent descends from, or null when unknown.")'),
        ('holderId: z.string().describe("The id of the holder that leases the agent.")', 'holderId: AGENT_ID.describe("The id of the holder that leases the agent.")'),
        ('agents: z.record(z.string(), z.string()).describe("The name of each agent, keyed by agent id.")', 'agents: z.record(AGENT_ID, z.string()).describe("The name of each agent, keyed by agent id.")'),
        ('id: z.string().describe("The id of the pack\'s root agent.")', 'id: AGENT_ID.describe("The id of the pack\'s root agent.")'),
    ],
    "shapes/spawn.ts": [
        ('...namedId("Id of the agent the lease operation acted on.",', '...namedId(AGENT_ID, "Id of the agent the lease operation acted on.",'),
    ],
    "shapes/machine.ts": [
        ('...namedId("The id of the other orch.",', '...namedId(AGENT_ID, "The id of the other orch.",'),
    ],
    "shapes/queue.ts": [
        ('agentId: z.string().describe("The ID of the agent assigned to the attempt.")', 'agentId: AGENT_ID.describe("The ID of the agent assigned to the attempt.")'),
        ('scopeAgentId: z.string().nullable()', 'scopeAgentId: AGENT_ID.nullable()'),
    ],
    "shapes/log.ts": [
        ('agentId: z.string().optional().describe("The agent the line is about.")', 'agentId: AGENT_ID.optional().describe("The agent the line is about.")'),
    ],
    "bridge.ts": [
        ('agentId: z.string().describe("The id of the agent asking.")', 'agentId: AGENT_ID.describe("The id of the agent asking.")'),
    ],
    "notify.ts": [
        ('spawnedBy: z.string().optional().describe("The id of the agent that spawned this one, when another agent did.")', 'spawnedBy: AGENT_ID.optional().describe("The id of the agent that spawned this one, when another agent did.")'),
    ],
    "methods.ts": [
        ('scope: z.strictObject({ agentId: nonBlank.optional().describe("The agent the tasks are queued for.")', 'scope: z.strictObject({ agentId: AGENT_ID.optional().describe("The agent the tasks are queued for.")'),
        ('"drop-question": z.strictObject({ agentId: nonBlank.describe("The id of the agent that asked the question.")', '"drop-question": z.strictObject({ agentId: AGENT_ID.describe("The id of the agent that asked the question.")'),
        ('"await-answer": z.strictObject({ agentId: nonBlank.describe("The id of the agent that asked the question.")', '"await-answer": z.strictObject({ agentId: AGENT_ID.describe("The id of the agent that asked the question.")'),
        ('self: z.strictObject({ id: z.string().nullable().describe("The identifier.")', 'self: z.strictObject({ id: AGENT_ID.nullable().describe("The identifier.")'),
    ],
}


def import_path(rel: str) -> str:
    depth = rel.count("/")
    return ("./" if depth == 1 else "./shapes/") + "ids.ts" if depth == 0 or depth == 1 else ""


def main() -> int:
    bad = 0
    for rel, edits in EDITS.items():
        path = ROOT + rel
        text = open(path).read()
        for old, new in edits:
            n = text.count(old)
            if n != 1:
                print(f"{rel}: {n} matches for {old[:70]}")
                bad += 1
                continue
            text = text.replace(old, new)
        if "AGENT_ID" in text and "import { AGENT_ID }" not in text and rel != "shapes/text.ts":
            spec = "./ids.ts" if rel.startswith("shapes/") else "./shapes/ids.ts"
            text = IMPORT.replace("{}", spec) + text
        open(path, "w").write(text)
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
