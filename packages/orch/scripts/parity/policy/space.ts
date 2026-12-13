import { call, printCalls } from "../calls.ts";
import { repoRootOf } from "../../../src/policy/space.ts";

printCalls([
  call("repoRootOf", repoRootOf, null),
  call("repoRootOf", repoRootOf, ""),
  call("repoRootOf", repoRootOf, "/"),
  call("repoRootOf", repoRootOf, "/tmp/é"),
]);
