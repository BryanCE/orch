import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { isAnyFile, sourceFilesUnder } from "./helpers/sources.ts";

const root = join(import.meta.dir, "..");

describe("the loopback host has one definition", () => {
  test("only src/protocol/discovery.ts names 127.0.0.1", () => {
    const offenders = ["src", "extensions", "bin"]
      .flatMap((directory) => sourceFilesUnder(root, directory, isAnyFile))
      .filter((file) => file !== "src/protocol/discovery.ts")
      .filter((file) => readFileSync(join(root, file), "utf8").includes("127.0.0.1"));
    expect(offenders).toEqual([]);
  });
});
