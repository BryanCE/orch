import { call, printCalls } from "../calls.ts";
import { renderScores } from "../../../src/commands/council.ts";
import type { ResultOf } from "../../../src/protocol/methods.ts";

type CouncilScores = ResultOf<"council-scores">;

const empty: CouncilScores = {
  name: "empty",
  directory: "/tmp/council",
  members: [],
  reviews: [],
  scale: 10,
  stop: { stop: "rounds", rounds: 2 },
  closedAt: null,
  stopped: null,
};
const mixed: CouncilScores = {
  name: "review",
  directory: "/tmp/council",
  members: ["alpha", "模型"],
  reviews: [
    { round: 1, member: "alpha", score: 8, problem: null, scoredAt: 10, model: "provider/model", cost: 0.25 },
    { round: 1, member: "模型", score: null, problem: null, scoredAt: null, model: null, cost: null },
    { round: 2, member: "alpha", score: null, problem: "bad review", scoredAt: 20, model: "provider/new", cost: 0.5 },
  ],
  scale: 10,
  stop: { stop: "score", targetScore: 8, patience: 2 },
  closedAt: null,
  stopped: null,
};
const running: CouncilScores = {
  name: "running",
  directory: "/tmp/council",
  members: ["member"],
  reviews: [{ round: 1, member: "member", score: null, problem: null, scoredAt: null, model: null, cost: null }],
  scale: 5,
  stop: { stop: "score", targetScore: 4, patience: 1 },
  closedAt: null,
  stopped: null,
};
const closed: CouncilScores = {
  name: "closed",
  directory: "/tmp/council",
  members: ["member"],
  reviews: [{ round: 3, member: "member", score: 10, problem: null, scoredAt: 30, model: "model", cost: 0 }],
  scale: 10,
  stop: { stop: "rounds", rounds: 3 },
  closedAt: 40,
  stopped: "reached target",
};

printCalls([
  call("renderScores", renderScores, empty),
  call("renderScores", renderScores, mixed),
  call("renderScores", renderScores, running),
  call("renderScores", renderScores, closed),
]);
