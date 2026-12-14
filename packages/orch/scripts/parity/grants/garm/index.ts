#!/usr/bin/env bun
/** Records each garm call's parsed request and result across answers and process failures. */
import { call, printCalls } from "../../calls.ts";
import { garmOf } from "../../../../src/grants/garm/index.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { GrantAction } from "../../../../src/types/store.ts";
import { garmBinary } from "../../../../src/grants/garm/binary.ts";
import type { GarmCommand, GarmExit, GarmRunner } from "../../../../src/grants/garm/binary.ts";

interface Case {
  readonly method: string;
  readonly mode: string;
}

const replies: Readonly<Record<string, unknown>> = {
  state: { signing: null },
  pending: { requests: [] },
  request: { request: { id: "r1", action: { kind: "command.run", params: { cmd: "ls" } }, by: null, at: 5 }, new: true },
  admit: { granted: true },
  spend: { spent: true },
  approve: { id: "r1", expires: 500 },
  deny: { id: "r1" },
  challenge: { id: "r1", nonce: "n1", action: { kind: "command.run", params: { cmd: "ls" } }, expires: 500, signer: { signer: "pin", key_name: "primary" } },
  "approve-signed": { id: "r1", expires: 500 },
  "set-signing": { state: "ready", key_name: "primary" },
};

function runCase(test: Case): unknown {
  const commands: { args: readonly string[]; input: unknown }[] = [];
  const runner: GarmRunner = (command: GarmCommand): GarmExit => {
    const input: unknown = JSON.parse(command.input);
    commands.push({ args: command.args, input });
    if (test.mode === "unstarted") return { kind: "unstarted", message: "no such file" };
    if (test.mode === "exit") return { kind: "exited", status: 4, stdout: "", stderr: "pin wrong" };
    if (test.mode === "refused") return { kind: "exited", status: 0, stdout: JSON.stringify({ refused: { code: "not-approved", message: "nobody signed" } }), stderr: "" };
    if (test.mode === "shape") return { kind: "exited", status: 0, stdout: JSON.stringify({ ok: "wrong shape" }), stderr: "" };
    if (typeof input !== "object" || input === null || !("op" in input) || typeof input.op !== "string") throw new Error("invalid request");
    return { kind: "exited", status: 0, stdout: JSON.stringify({ ok: replies[input.op] }), stderr: "" };
  };
  const garm = garmOf(orchDirAt("/orch"), { key_name: "primary", challenge_ttl_ms: 1000, call_timeout_ms: 1000, approval_ttl_ms: 500 }, runner);
  const action: GrantAction = { kind: "command.run", params: { cmd: "ls" } };
  try {
    let result: unknown;
    switch (test.method) {
      case "Signing": result = garm.signing(); break;
      case "Pending": result = garm.pending(); break;
      case "Request": result = garm.request(action, null, true); break;
      case "Gate": result = garm.gate(action, null); break;
      case "Spend": result = garm.spend(action, null); break;
      case "Approve": result = garm.approve("r1"); break;
      case "Deny": result = garm.deny("r1"); break;
      case "Challenge": result = garm.challenge("r1"); break;
      case "ApproveSigned": result = garm.approveSigned("r1", "n1", "sig"); break;
      case "SetSigning": result = garm.setSigning("off", null); break;
      default: throw new Error(`unknown method ${test.method}`);
    }
    return { result, commands };
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    return { error: test.mode === "shape" ? "wrong shape" : message.replaceAll(garmBinary(), "<garm>"), commands };
  }
}

const cases: readonly Case[] = [
  ...["Signing", "Pending", "Request", "Gate", "Spend", "Approve", "Deny", "Challenge", "ApproveSigned", "SetSigning"].map((method) => ({ method, mode: "answer" })),
  { method: "Deny", mode: "refused" },
  { method: "Pending", mode: "exit" },
  { method: "Pending", mode: "unstarted" },
  { method: "Pending", mode: "shape" },
];
printCalls(cases.map((test) => call("Garm", runCase, test)));
