import { call, printCalls } from "../calls.ts";
import { refuseForeignTarget } from "../../../src/entities/resolve.ts";

printCalls([
  call("refuseForeignTarget", refuseForeignTarget, "agent"),
  call("refuseForeignTarget", refuseForeignTarget, "héllo"),
  call("refuseForeignTarget", refuseForeignTarget, ""),
]);
