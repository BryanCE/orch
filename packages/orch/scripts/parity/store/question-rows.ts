#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { pendingQuestion, pendingQuestions, questionById, questionOptionsOf, recordQuestion } from "../../../src/store/question-rows.ts";
import type { QuestionOption } from "../../../src/protocol/bridge.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const arg = process.argv[2];
if (arg === undefined) { console.error("usage: scripts/parity/store/question-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg));
const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result: result === undefined ? null : result }); };
const options: QuestionOption[] = [
  { id: "yes", label: "Yes", kind: "allow-once" },
  { id: "free", label: "Other", kind: "choice" },
];
if (!process.argv.includes("--read-only")) {
  recordQuestion(dir, { id: "q-a", agentId: "agent-a", question: "Continue?", askedAt: 10, options, supersede: false });
  recordQuestion(dir, { id: "q-b", agentId: "agent-a", question: "Second?", askedAt: 20, options: [], supersede: true });
  recordQuestion(dir, { id: "q-c", agentId: "agent-b", question: "Pick?", askedAt: 15, options, supersede: false });
}
record("questionById", ["q-a"], questionById(dir, "q-a"));
record("questionById", ["missing"], questionById(dir, "missing"));
record("pendingQuestion", ["agent-a"], pendingQuestion(dir, "agent-a"));
record("pendingQuestion", ["missing"], pendingQuestion(dir, "missing"));
record("pendingQuestions", [], pendingQuestions(dir));
record("questionOptionsOf", ["q-c"], questionOptionsOf(dir, "q-c"));
record("questionOptionsOf", ["missing"], questionOptionsOf(dir, "missing"));
closeAllStores();
printCalls(calls);
