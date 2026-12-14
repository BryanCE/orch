#!/usr/bin/env bun
/** Records the boot of an orchd whose file is a fixed code file in an isolated directory. */
import { writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { call, printCalls } from "../../calls.ts";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: bun <parity script> <temporary directory>");
const entrypoint = join(resolve(arg), "orchd");
writeFileSync(entrypoint, "daemon code\n");
process.env.ORCHD_ENTRYPOINT = entrypoint;
const { boot } = await import("../../../../src/daemon/server/boot.ts");

printCalls([
  call("boot", () => ({ namesItsFile: boot.entrypoint === entrypoint, codeHash: boot.codeHash })),
]);
