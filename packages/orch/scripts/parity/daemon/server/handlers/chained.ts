import { call, printCalls } from "../../../calls.ts";
import { refuseChained } from "../../../../../src/daemon/server/handlers/chained.ts";
function run(peer: string | undefined, host: string) { try { refuseChained({ peer } as never, host); return null; } catch (error) { return { error: error instanceof Error ? error.message : String(error) }; } }
printCalls([call("RefuseChained",run,undefined,"host-a"),call("RefuseChained",run,"peer-a","host-b")]);
