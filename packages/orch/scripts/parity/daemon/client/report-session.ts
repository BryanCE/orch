import { call, printCalls } from "../../calls.ts";
import { LAUNCH_ENV } from "../../../../src/identity/launch.ts";
import { presenceSession } from "../../../../src/daemon/client/report-session.ts";

process.env[LAUNCH_ENV] = "";
printCalls([call("presenceSession", presenceSession)]);
