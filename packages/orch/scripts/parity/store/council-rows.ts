#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { getAdapter } from "../../../src/adapters/registry.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { askReview, closeCouncil, councilAt, councilMembersOf, councilReviewsOf, insertCouncil, lastRound, scoreReview, waitingReview } from "../../../src/store/council-rows.ts";
import type { CouncilMember, CouncilRecord, ReviewOutcome } from "../../../src/types/council.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: council-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg)); const council: CouncilRecord = { id: "council-a", name: "alpha", directory: "/tmp/alpha", convenedBy: "agent-a", scale: 10, convenedAt: 10, closedAt: null }; const members: CouncilMember[] = [{ agentId: "agent-a", name: "Ada" }];
if (!process.argv.includes("--read-only")) { const adapter = getAdapter("pi"); if (adapter === undefined) throw new Error("missing pi adapter"); ensureHarness(dir, adapter.id, adapter.id, 1); insertAgent(dir, { id: "agent-a", harnessId: adapter.id, host: { id: hostIdFrom("host-a"), name: "local", os: "linux" }, cwd: "/tmp", name: "agent-a", createdAt: 2 }); insertCouncil(dir, council, members); askReview(dir, { dispatchId: "dispatch-a", councilId: council.id, round: 1, member: "Ada", askedAt: 11 }); const outcome: ReviewOutcome = { score: 8 }; scoreReview(dir, "dispatch-a", 12, outcome); closeCouncil(dir, council.id, 13); }
const calls: ParityCall[] = [{ fn: "councilAt", args: [council.directory], result: councilAt(dir, council.directory) }, { fn: "councilMembersOf", args: [council.id], result: councilMembersOf(dir, council.id) }, { fn: "lastRound", args: [council.id], result: lastRound(dir, council.id) }, { fn: "waitingReview", args: ["dispatch-a"], result: waitingReview(dir, "dispatch-a") }, { fn: "councilReviewsOf", args: [council.id], result: councilReviewsOf(dir, council.id) }]; closeAllStores(); printCalls(calls);
