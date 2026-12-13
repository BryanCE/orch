/** Writes one exported protocol file. With `--check` it writes nothing and fails when the file on disk is not what its source says now. */
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";

/** What an export made: the file's text, or the reasons it cannot be written. */
export type Exported = { text: string } | { problems: string[] };

/** The file an export writes: its path, the name a message calls it, and the source it is made from. */
export interface ExportedFile { path: string; name: string; source: string }

function readCurrent(path: string): string | null {
  try {
    return readFileSync(path, "utf8");
  } catch {
    return null;
  }
}

export function emit(label: string, file: ExportedFile, exported: Exported): void {
  if ("problems" in exported) {
    for (const problem of exported.problems) console.error(`${label}: ${problem}`);
    process.exit(1);
  }
  if (process.argv.includes("--check")) {
    if (readCurrent(file.path) !== exported.text) {
      console.error(`${label}: ${file.name} does not match ${file.source}; run \`bun run protocol\``);
      process.exit(1);
    }
    return;
  }
  mkdirSync(dirname(file.path), { recursive: true });
  writeFileSync(file.path, exported.text);
  console.log(`${label}: wrote ${file.path}`);
}
