#!/usr/bin/env bun
/** Records terminal signer commands, trimmed output, cancellation and runner failures. */
import { call, printCalls } from "../../calls.ts";
import { runGuard } from "../../../../src/grants/garm/terminal.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { garmBinary } from "../../../../src/grants/garm/binary.ts";
import type { GarmCommand, GarmExit, GarmRunner } from "../../../../src/grants/garm/binary.ts";

interface Case { readonly verb: "enroll" | "sign" | "forget"; readonly mode: string }
function runCase(test: Case): unknown {
  const commands: { args: readonly string[]; input: string }[] = [];
  const runner: GarmRunner = (command: GarmCommand): GarmExit => {
    commands.push({ args: command.args, input: command.input });
    if (test.mode === "unstarted") return { kind: "unstarted", message: "no such file" };
    if (test.mode === "cancel") return { kind: "exited", status: 3, stdout: "", stderr: "" };
    if (test.mode === "exit") return { kind: "exited", status: 4, stdout: "", stderr: "" };
    return { kind: "exited", status: 0, stdout: " signed output \n", stderr: "" };
  };
  try {
    return { result: runGuard(orchDirAt("/orch"), test.verb, { kind: "pin", keyName: "primary" }, "payload", runner), commands };
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    return { error: message.replaceAll(garmBinary(), "<garm>"), commands };
  }
}

printCalls([
  call("RunGuard", runCase, { verb: "enroll", mode: "answer" }),
  call("RunGuard", runCase, { verb: "sign", mode: "answer" }),
  call("RunGuard", runCase, { verb: "forget", mode: "answer" }),
  call("RunGuard", runCase, { verb: "sign", mode: "cancel" }),
  call("RunGuard", runCase, { verb: "sign", mode: "exit" }),
  call("RunGuard", runCase, { verb: "sign", mode: "unstarted" }),
]);
