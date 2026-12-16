import type { OrchDir } from "../src/types/core.ts";
import { afterEach, expect, test } from "bun:test";
import { closeAllStores } from "../src/store/connection.ts";
import { endAgent } from "../src/store/agent-rows.ts";
import { pendingQuestions, recordQuestion } from "../src/store/question-rows.ts";
import { seedAgentRow } from "./helpers/agent.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const dirs: OrchDir[] = [];
afterEach(() => { closeAllStores(); while (dirs.length) removeTempDir(dirs.pop()!); });

test("ending an agent closes its open question: an ended agent can never read an answer", () => {
  const d = tempOrchDir("orch-ended-questions-");
  dirs.push(d);
  seedAgentRow(d, { id: "asker", kind: "session", createdAt: 1 });
  recordQuestion(d, { id: "q-open", agentId: "asker", question: "Continue?", askedAt: 2, options: [], supersede: false });
  endAgent(d, "asker", 3, null);
  expect(pendingQuestions(d)).toEqual([]);
});
