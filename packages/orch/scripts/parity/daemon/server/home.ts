import { call, printCalls } from "../../../calls.ts";
import { homeLabel } from "../../../../src/daemon/server/home.ts";

const names = ["worker", "", "fleet/worker", "模型", "orch"];
printCalls(names.map((name) => call("homeLabel", homeLabel, name)));
