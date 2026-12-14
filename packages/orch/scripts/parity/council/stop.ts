import { call, printCalls } from "../calls.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { councilStop, roundMean, roundMeans, stopReason, stopRule } from "../../../src/council/stop.ts";

const calls = [
  call("councilStop", councilStop, { ...SETTINGS_DEFAULTS.council, stop: "rounds" }),
  call("councilStop", councilStop, { ...SETTINGS_DEFAULTS.council, stop: "score" }),
  call("roundMean", roundMean, []),
  call("roundMean", roundMean, [{ score: null }, { score: 7 }, { score: 9 }]),
  call("roundMeans", roundMeans, [{ round: 2, score: 5 }, { round: 1, score: null }, { round: 2, score: 7 }, { round: 3, score: 6 }]),
  call("stopReason", stopReason, { stop: "rounds", rounds: 3 }, 3, []),
  call("stopReason", stopReason, { stop: "rounds", rounds: 3 }, 2, []),
  call("stopReason", stopReason, { stop: "score", targetScore: 8, patience: 1 }, 3, [{ round: 1, mean: 8 }]),
  call("stopReason", stopReason, { stop: "score", targetScore: 9, patience: 0 }, 3, [{ round: 1, mean: 5 }, { round: 2, mean: 4 }, { round: 3, mean: 3 }]),
  call("stopReason", stopReason, { stop: "score", targetScore: 9, patience: 2 }, 3, [{ round: 1, mean: 5 }, { round: 2, mean: 6 }]),
  call("stopRule", stopRule, { stop: "rounds", rounds: 3 }),
  call("stopRule", stopRule, { stop: "score", targetScore: 9, patience: 1 }),
  call("stopRule", stopRule, { stop: "score", targetScore: 1000000, patience: 1 }),
  call("stopRule", stopRule, { stop: "score", targetScore: 0.1, patience: 0 }),
];
printCalls(calls);
