import { call, printCalls } from "../../calls.ts";
import { presenceSession } from "../../../../src/daemon/client/report-session.ts";

process.env.ORCH_AGENT_ID = "";
printCalls([call("presenceSession", presenceSession)]);
