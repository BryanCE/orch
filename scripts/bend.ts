import { spawnSync } from "node:child_process";

/** Run bend with these arguments. bend lives in WSL only, so on Windows this calls it through wsl.exe in the same directory. */
const args = process.argv.slice(2);
const run = process.platform === "win32"
  ? spawnSync("wsl.exe", ["--cd", process.cwd(), "--exec", "bash", "-ic", 'exec bend "$@"', "bend", ...args], { stdio: "inherit" })
  : spawnSync("bend", args, { stdio: "inherit" });
process.exit(run.status ?? 1);
