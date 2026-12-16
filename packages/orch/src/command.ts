import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

/** The limits of one command and the text its stdin gets. */
export interface CommandOptions {
  readonly timeout?: number;
  readonly maxBuffer?: number;
  readonly input?: string;
}

/** Run a command beside the event loop, so this process serves its other callers while the command runs.
 *  Its stdin closes after `input`. A failure rejects with the exit `code`, `stdout` and `stderr`. */
export async function runCommand(file: string, args: readonly string[], options: CommandOptions = {}): Promise<{ stdout: string; stderr: string }> {
  const { input, ...limits } = options;
  const running = execFileAsync(file, [...args], { encoding: "utf8", windowsHide: true, ...limits });
  running.child.stdin?.end(input);
  return await running;
}
