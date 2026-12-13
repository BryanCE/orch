import { call, printCalls } from "../calls.ts";
import { destinationHost, orchSshFiles } from "../../../src/hosts/keys.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

printCalls([
  call("orchSshFiles", orchSshFiles, orchDirAt("/tmp/orch")),
  call("destinationHost", destinationHost, "agent@example.test"),
  call("destinationHost", destinationHost, "2001:db8::1"),
]);
