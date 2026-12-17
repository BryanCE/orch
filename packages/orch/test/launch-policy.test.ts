import { afterEach, describe, expect, test } from "bun:test";
import { launchPolicy } from "../src/daemon/server/launch-policy.ts";
import { resolveAdapterOrDie } from "../src/daemon/server/spawn/models.ts";
import { testDaemonServices } from "./helpers/services.ts";
import { writeProjectSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

describe("launchPolicy", () => {
  const directories: string[] = [];
  afterEach(() => {
    for (const directory of directories.splice(0)) removeTempDir(directory);
  });
  function fixture() {
    const orchDir = tempOrchDir("orch-launch-policy-");
    const project = tempOrchDir("orch-launch-policy-");
    directories.push(orchDir, project);
    const services = testDaemonServices({ orchDir, models: { read: () => "", warm: () => Promise.resolve(), forget: () => undefined } });
    const request = { adapter: resolveAdapterOrDie("claude"), project, model: "haiku", name: "a", readOnly: null, worker: false };
    return { services, project, request };
  }
  const refusal = (message: string) => new Error(message);
  const projectPolicy = { workers: { compact_at_tokens: { claude: { haiku: 100000 } } }, models: { allowed: { claude: ["haiku"] } } };

  test("an agent that is not read-only takes its project's policy, compaction point included", () => {
    const { services, project, request } = fixture();
    writeProjectSettingsFixture(project, projectPolicy);
    const policy = launchPolicy(services, request, refusal, (name) => process.env[name]);
    expect(policy.env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0", CLAUDE_CODE_AUTO_COMPACT_WINDOW: "100000" });
    expect(policy.workers.readOnly).toBeNull();
    expect(policy.workers.compactAtTokens.claude).toEqual({ haiku: 100000 });
    expect(policy.allowedModels).toEqual(["haiku"]);
  });
  test("default settings disable git editor and credential prompts", () => {
    const { services, request } = fixture();
    const { env } = launchPolicy(services, request, refusal, (name) => process.env[name]);
    expect(env.GIT_EDITOR).toBe("true");
    expect(env.GIT_TERMINAL_PROMPT).toBe("0");
  });
  test("a project with no point launches with the default env", () => {
    const { services, request } = fixture();
    const policy = launchPolicy(services, request, refusal, (name) => process.env[name]);
    expect(policy.env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0" });
    expect(policy.allowedModels).toEqual([]);
  });
  test("two projects give two policies", () => {
    const { services, project, request } = fixture();
    const other = tempOrchDir("orch-launch-policy-");
    directories.push(other);
    writeProjectSettingsFixture(project, projectPolicy);
    expect(launchPolicy(services, request, refusal, (name) => process.env[name]).env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0", CLAUDE_CODE_AUTO_COMPACT_WINDOW: "100000" });
    expect(launchPolicy(services, { ...request, project: other }, refusal, (name) => process.env[name]).env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0" });
  });
  test("a read-only agent takes the read-only policy", () => {
    const { services, request } = fixture();
    const pi = { ...request, adapter: resolveAdapterOrDie("pi") };
    expect(launchPolicy(services, { ...pi, readOnly: { out: null } }, refusal, (name) => process.env[name]).workers.allowTools).toEqual(["read", "grep", "find", "ls", "orch_ask"]);
    const policy = launchPolicy(services, { ...pi, readOnly: { out: "/repo/out/a" } }, refusal, (name) => process.env[name]);
    expect(policy.workers.readOnly).toEqual({ out: "/repo/out/a" });
    expect(policy.workers.allowTools).toEqual(["read", "grep", "find", "ls", "edit", "write", "orch_ask"]);
    expect(launchPolicy(services, { ...request, readOnly: { out: "/repo/out" } }, refusal, (name) => process.env[name]).env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0", ORCH_READ_ONLY: "1", ORCH_OUT_DIR: "/repo/out" });
  });
  test("a worker launches with the role env alongside default env", () => {
    const { services, request } = fixture();
    const worker = launchPolicy(services, { ...request, worker: true }, refusal, (name) => process.env[name]);
    expect(worker.env).toEqual({ GIT_EDITOR: "true", GIT_SEQUENCE_EDITOR: "true", GIT_TERMINAL_PROMPT: "0", ORCH_WORKER: "1" });
    expect(worker.worker).toBe(true);
    expect(launchPolicy(services, request, refusal, (name) => process.env[name]).worker).toBe(false);
  });
  test("a harness that cannot refuse a tool call is refused read-only, with the one message", () => {
    const { services, request } = fixture();
    const codex = { ...request, adapter: resolveAdapterOrDie("codex"), name: "rev" };
    expect(() => launchPolicy(services, { ...codex, readOnly: { out: null } }, refusal, (name) => process.env[name])).toThrow("codex cannot run rev read-only: orch has no way to refuse its tool calls. Launch it on one of: pi, omp, claude.");
    expect(() => launchPolicy(services, codex, refusal, (name) => process.env[name])).not.toThrow();
  });
});
