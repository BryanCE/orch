import { call, printCalls } from "../../calls.ts";
import { piAdapter } from "../../../../src/adapters/pi.ts";
import { heldKeyOf } from "../../../../src/backends/held/index.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { BackendSpawnOpts } from "../../../../src/types/backend.ts";

function opts(key?: string): BackendSpawnOpts {
  return {
    form: "tui",
    orchDir: orchDirAt("/tmp/orch"),
    project: "/tmp/project",
    ...(key === undefined ? {} : { key }),
  };
}

const calls = [
  call("heldKeyOf", heldKeyOf, piAdapter, opts("0123456789")),
  call("heldKeyOf", heldKeyOf, piAdapter, opts("abcdefghij")),
  call("heldKeyOf", heldKeyOf, piAdapter, opts()),
  call("heldKeyOf", heldKeyOf, piAdapter, opts("")),
  call("heldKeyOf", heldKeyOf, piAdapter, opts("not-an-id")),
  call("heldKeyOf", heldKeyOf, piAdapter, opts("模型模型模型")),
];

printCalls(calls);
