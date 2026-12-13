import { authorizedIn,reportedOrch } from "../../../src/shared/host-authorize.ts";
import { call,printCalls } from "../calls.ts";
printCalls([call("authorizedIn",authorizedIn,"orch's key is authorized here."),call("authorizedIn",authorizedIn,"no"),call("reportedOrch",reportedOrch,"orch=/old\n orch=/new "),call("reportedOrch",reportedOrch,"orch=\nno")]);
