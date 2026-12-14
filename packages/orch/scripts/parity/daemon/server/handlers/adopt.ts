#!/usr/bin/env bun
/** Records the refusal to adopt an agent from an unreadable pane backend. */
import { adoptAgent } from "../../../../../src/daemon/server/handlers/adopt.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const params: ParamsOf<"adopt-agent"> = {
  form: "tui", key: "adopted", harnessId: "pi", backendId: "missing-backend", handle: "pane-1",
  cwd: "/work/project", name: "adopted", model: "test:model", spawner: "lead",
};

printCalls([call("adoptAgent", (input: ParamsOf<"adopt-agent">) => adoptAgent(state, input), params)]);
