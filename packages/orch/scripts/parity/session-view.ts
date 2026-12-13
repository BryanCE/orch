import { sessionViewValue } from "../../src/session-view.ts";
import type { SessionView } from "../../src/protocol/shapes/session.ts";
import { call, printCalls } from "./calls.ts";

const view: SessionView = { state: "working", model: "m", cost: 0 };
printCalls([
  call("sessionViewValue", sessionViewValue, view, "state"),
  call("sessionViewValue", sessionViewValue, view, "task"),
  call("sessionViewValue", sessionViewValue, null, "state"),
]);
