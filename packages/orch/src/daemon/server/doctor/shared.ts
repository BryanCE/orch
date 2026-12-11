import { execFile } from "node:child_process";
import { BYTES_PER_KIB, KIB_PER_MIB } from "../../../units.ts";
import { isRecord, errorMessage } from "../../../util.ts";

export function commandOutput(command: string, args: string[]): Promise<{ ok: boolean; output: string }> {
  return new Promise((resolve) => {
    execFile(command, args, { encoding: "utf8", maxBuffer: 64 * BYTES_PER_KIB * KIB_PER_MIB }, (error, stdout, stderr) => {
      const codeValue = isRecord(error) ? error.code : undefined;
      if (error && typeof codeValue !== "number") {
        resolve({ ok: false, output: errorMessage(error) });
        return;
      }
      const code = typeof codeValue === "number" ? codeValue : 0;
      resolve({ ok: code === 0, output: (stdout || stderr).trim() });
    });
  });
}

