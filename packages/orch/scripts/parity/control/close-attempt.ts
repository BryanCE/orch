import { call, printCalls } from "../calls.ts";
import { attemptClose } from "../../../src/control/close-attempt.ts";
import type { CloseTarget } from "../../../src/control/close-attempt.ts";

const target: CloseTarget = {
  backend: null,
  name: "worker",
  handle: null,
  key: "worker",
  recorded: { kind: "none" },
  placeKnown: false,
};
printCalls([call("attemptClose", attemptClose, target, { exitPollMs: 10, closeExitMs: 20 })]);
