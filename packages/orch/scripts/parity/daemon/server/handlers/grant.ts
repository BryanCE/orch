#!/usr/bin/env bun
/** Records the refusal a non-operator gets when it tries to decide a grant. */
import { notTheHuman } from "../../../../../src/daemon/server/handlers/grant.ts";
import { call, printCalls } from "../../../calls.ts";

/** The refusal is the error a handler throws, so the script throws it and `call` records its message. */
function refuse(id: string): never {
  throw notTheHuman(id);
}

printCalls([
  call("notTheHuman", refuse, "g1"),
  call("notTheHuman", refuse, ""),
  call("notTheHuman", refuse, "grant-42"),
  call("notTheHuman", refuse, "模型-α"),
]);
