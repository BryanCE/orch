import { describe, expect, test } from "bun:test";
import { HELD_LOCKS_ENV, heldPatterns, lockedCommandLine, matchedPatterns, wholeCommandMatch } from "../src/policy/command-gate.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { sourceFilesUnder } from "./helpers/sources.ts";

describe("matchedPatterns", () => {
  const patterns = ["bun test", "git push"];

  test("matches a pattern at the start, after a separator, after a prefix command, and inside quotes", () => {
    expect(matchedPatterns("bun test src", patterns)).toEqual(["bun test"]);
    expect(matchedPatterns("cd app && bun test", patterns)).toEqual(["bun test"]);
    expect(matchedPatterns("timeout 60 bun  test", patterns)).toEqual(["bun test"]);
    expect(matchedPatterns("powershell.exe -Command \"cd x; bun test a.ts\"", patterns)).toEqual(["bun test"]);
    expect(matchedPatterns("bun test; git push origin", patterns)).toEqual(["bun test", "git push"]);
  });

  test("never matches a longer word", () => {
    expect(matchedPatterns("bun testing", patterns)).toEqual([]);
    expect(matchedPatterns("xbun test", patterns)).toEqual([]);
    expect(matchedPatterns("echo git pushed", patterns)).toEqual([]);
  });

  test("matches command words, never plain quoted or heredoc text that merely contains the pattern", () => {
    const gated = ["bun test", "bunx tsc"];
    const cases: [string, string[]][] = [
      ['echo "remember to run bun test"', []],
      ['grep -r "bunx tsc" docs/', []],
      ["cat > s.sh <<'EOF'\nbun test\nEOF\n", []],
      ["bun test && x", ["bun test"]],
      ["true | bun test", ["bun test"]],
      ["echo $(bun test)", ["bun test"]],
      ['echo "x $(bun test)"', ["bun test"]],
      ["echo `bun test`", ["bun test"]],
      ["bash -c \"bun test\"", ["bun test"]],
      ["sh -c 'cd a && bun test'", ["bun test"]],
      ['cmd /c "bun test"', ["bun test"]],
      ["wsl -e bun test", ["bun test"]],
      ["sudo -u x env FOO=1 timeout 60 bun test", ["bun test"]],
      ["sudo env FOO=1 bun test", ["bun test"]],
      ["FOO=1 bun test", ["bun test"]],
      ["env bun test packages/orch/test/a.test.ts", ["bun test"]],
      ["nice -n 10 bun test", ["bun test"]],
      ["timeout 60 bun  test", ["bun test"]],
      ["if bun test; then echo ok; fi", ["bun test"]],
      ["find . -name x | xargs -n 1 bun test", ["bun test"]],
      ["bun test packages/orch/test/a.test.ts", ["bun test"]],
      ["bun testing", []],
      ["echo bun test", []],
      ["echo 'bash -c \"bun test\"'", []],
      ['git commit -m "bun test passes"', []],
      ["bunx tsc", ["bunx tsc"]],
      ["bunx tsc --noEmit", ["bunx tsc"]],
      ["bun test 2>&1 | tail -20", ["bun test"]],
      ["# bun test", []],
    ];
    for (const [command, expected] of cases) {
      expect(matchedPatterns(command, gated), command).toEqual(expected);
    }
  });

  test("ignores a blank pattern", () => {
    expect(matchedPatterns("anything", ["", "  "])).toEqual([]);
  });

  test("matches a program run by its full path", () => {
    expect(matchedPatterns("/usr/bin/bun test src", patterns)).toEqual(["bun test"]);
    expect(matchedPatterns("C:\\tools\\bun test", patterns)).toEqual(["bun test"]);
  });

});

describe("gated_commands", () => {
  const gated = ["ssh", "ssh.exe", "scp", "sftp", "rsync"];

  test("orch gates no command until the human lists one", () => {
    expect(lockedCommandLine("ssh prod uptime", SETTINGS_DEFAULTS.gated_commands)).toBeUndefined();
  });

  test("an agent's listed ssh, scp, sftp or rsync goes to the human for a grant", () => {
    for (const command of ["ssh prod uptime", "scp a prod:/tmp", "sftp prod", "rsync -a . prod:/srv", "cd x && ssh -p 2222 me@10.0.0.4"]) {
      expect(lockedCommandLine(command, gated), command).toBeDefined();
    }
  });

  test("Windows ssh run from WSL by its full path is gated too", () => {
    expect(lockedCommandLine("/mnt/c/Windows/System32/OpenSSH/ssh.exe prod", gated)).toBeDefined();
    expect(lockedCommandLine("ssh.exe prod", gated)).toBeDefined();
  });

  test("reading ssh files or pushing with git is not reaching a machine", () => {
    for (const command of ["cat ~/.ssh/config", "ls ~/.ssh", "git push origin main", "grep sshd_config notes.md"]) {
      expect(lockedCommandLine(command, gated), command).toBeUndefined();
    }
  });
});

describe("wholeCommandMatch", () => {
  test("matches the bare command, with redirects or a pipe after it", () => {
    expect(wholeCommandMatch("bun test", ["bun test"])).toBe("bun test");
    expect(wholeCommandMatch("cd app && bun test 2>&1 | tail -20", ["bun test"])).toBe("bun test");
    expect(wholeCommandMatch("powershell.exe -Command \"cd x; bun test\"", ["bun test"])).toBe("bun test");
  });

  test("never matches the command with arguments of its own", () => {
    expect(wholeCommandMatch("bun test test/a.test.ts", ["bun test"])).toBeUndefined();
    expect(wholeCommandMatch("bun testing", ["bun test"])).toBeUndefined();
  });
});

describe("lockedCommandLine", () => {
  test("wraps a match in orch lock and quotes the original command", () => {
    const wrapped = lockedCommandLine("cd app && bun test 'a b'", ["bun test"]);
    expect(wrapped).toMatch(/orch\.js' lock -- 'cd app && bun test '\\''a b'\\'''$/);
  });

  test("leaves a command with no match alone", () => {
    expect(lockedCommandLine("ls -la", ["bun test"])).toBeUndefined();
  });

  test("never wraps a command that is already wrapped", () => {
    const wrapped = lockedCommandLine("bun test", ["bun test"]);
    if (wrapped === undefined) throw new Error("expected a wrapped command");
    expect(lockedCommandLine(wrapped, ["bun test"])).toBeUndefined();
  });

  test("never wraps a command the agent already sent through orch lock", () => {
    expect(lockedCommandLine("orch lock -- 'bun test a.ts'", ["bun test"])).toBeUndefined();
  });
});

describe("heldPatterns", () => {
  test("reads the patterns an ancestor orch lock exported", () => {
    expect(heldPatterns({ [HELD_LOCKS_ENV]: "bun test\ngit push" })).toEqual(["bun test", "git push"]);
    expect(heldPatterns({})).toEqual([]);
  });
});

describe("one ruling for an agent's commands", () => {
  const MATCHERS = /\b(?:lockedCommandLine|matchedPatterns|wholeCommandMatch)\b/;
  const RULERS = new Set(["src/daemon/server/handlers/tool-gate.ts", "src/daemon/server/handlers/command-lock.ts", "src/policy/command-gate.ts"]);

  test("only orchd's tool gate and the lock handler match a command: no harness matches one itself", () => {
    const root = join(import.meta.dir, "..");
    const offenders = ["src", "extensions"]
      .flatMap((directory) => sourceFilesUnder(root, directory))
      .filter((file) => !RULERS.has(file) && MATCHERS.test(readFileSync(join(root, file), "utf8")));
    expect(offenders).toEqual([]);
  });
});
