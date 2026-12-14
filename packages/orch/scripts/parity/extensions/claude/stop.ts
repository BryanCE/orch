import { call, printCalls } from "../../calls.ts";
import { stopWakesLater } from "../../../../extensions/claude/stop.ts";

printCalls([
  call("stopWakesLater", stopWakesLater, { background_tasks: [{ id: "b1" }], session_crons: [] }),
  call("stopWakesLater", stopWakesLater, { background_tasks: [], session_crons: [{ id: "c1" }] }),
  call("stopWakesLater", stopWakesLater, { background_tasks: [], session_crons: [] }),
  call("stopWakesLater", stopWakesLater, {}),
]);
