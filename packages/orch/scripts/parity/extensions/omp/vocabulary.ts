import { call, printCalls } from "../../calls.ts";
import { OMP_TOOLS, OMP_IDENTITY } from "../../../../extensions/omp/vocabulary.ts";

printCalls([
  call("OMP_TOOLS", () => OMP_TOOLS),
  call("OMP_IDENTITY", () => OMP_IDENTITY),
]);
