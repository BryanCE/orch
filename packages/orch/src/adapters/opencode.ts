import { buildHeadlessArgv, type AgentState } from "../shared/harness.ts";
import { HARNESS_SESSION_ENV } from "../shared/session-env.ts";
import { posix } from "../shared/prerequisites.ts";
import { isRecord } from "../util.ts";
import { textValue } from "../text.ts";
import { opencodeServerDriver } from "./opencode-driver.ts";
import type { AdapterCommand, AgentAdapter, Extensions, LifecycleVerb, ModelCatalogue, Prerequisite, ResultExtractionInput, SpawnOpts, StateDetectionInput, MessageRequest } from "../types/adapter.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { FormId } from "../types/form.ts";

/** opencode installs one binary that is its terminal program, its server and its ACP binding. */
const OPENCODE_INSTALL: Prerequisite = {
  install: { ...posix("curl -fsSL https://opencode.ai/v2/install | bash"), windows: "npm i -g @opencode/cli" },
  docsUrl: "https://opencode.ai/docs/",
  signIn: "opencode auth login",
};

/** opencode lists its models one `provider/model` per line. */
const MODELS_ARGV = ["models"] as const;
const MODEL_LINE = /^[\w.-]+\/\S+$/;

/** The JSON records of `opencode run --format json`, one per line. */
function runRecords(output: string | undefined): Record<string, unknown>[] {
  return (output ?? "").split(/\r?\n/).flatMap((line) => {
    if (!line.trim()) return [];
    try {
      const parsed: unknown = JSON.parse(line);
      return isRecord(parsed) ? [parsed] : [];
    } catch {
      return [];
    }
  });
}

/**
 * opencode adapter. Its `server` form is the integration: orchd starts a private `opencode serve`
 * and drives the agent over its HTTP API and event stream (`opencode-server.ts`), the way t3code
 * does. The `tui` form runs opencode's own terminal program with no presence of its own, and
 * `oneshot` runs `opencode run --format json`.
 */
class OpencodeAdapter implements AgentAdapter {
  readonly id = "opencode" as const;
  readonly install = OPENCODE_INSTALL;
  /** opencode runs natively: orchd starts its own server and drives it over the server API. */
  readonly preferredForm: FormId = "server";
  readonly skillsDir = null;

  /** opencode exports OPENCODE=1 and its session id into every shell it runs. */
  readonly sessionEnvMarker = HARNESS_SESSION_ENV.opencode.marker;
  readonly sessionIdEnv = HARNESS_SESSION_ENV.opencode.sessionId;

  readonly thinking = null;
  readonly workerLaunch = null;
  readonly modelControl = null;
  readonly lifecycleControl = { lifecycleCmd: (verb: LifecycleVerb): { text: string } | undefined => verb === "restart" ? { text: "/exit" } : undefined };
  readonly sessionView = null;
  readonly workspaceTrust = null;
  readonly shim = null;
  readonly settingsFile = null;
  readonly defaultModel = null;
  readonly models = { listModels: (catalogue: ModelCatalogue): readonly HarnessModel[] => this.listModels(catalogue) };
  readonly modelWarm = { warmModels: (catalogue: ModelCatalogue): Promise<void> => catalogue.warm("opencode", MODELS_ARGV) };
  readonly compaction = null;
  /** orch loads nothing into an opencode session. */
  readonly extensions: Extensions = [{ id: "native", bridge: null, hooks: null, supported: null }];
  readonly version = null;
  /** `opencode acp` speaks ACP on its stdio and keeps its sessions in opencode's own store, which
   *  the terminal program reads too. */
  readonly acp = {
    argv: (_opts: SpawnOpts): readonly string[] => ["opencode", "acp"],
    env: (_opts: SpawnOpts): Readonly<Record<string, string>> => ({}),
    sharesSessions: true,
    install: OPENCODE_INSTALL,
  };
  readonly server = opencodeServerDriver;
  readonly resume = {
    argv: (opts: SpawnOpts, sessionId: string): readonly string[] => [...this.interactiveArgv(opts), "--session", sessionId],
  };
  readonly commandGate = false;
  readonly readOnly = null;

  /** Marker consumed by callers that render heuristic states with a dagger. */
  readonly stateFallback = true;

  /** opencode's terminal program takes no model flag; it starts on its own default. */
  interactiveArgv(_opts: SpawnOpts): readonly string[] {
    return ["opencode"];
  }

  headlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return buildHeadlessArgv("opencode", ["run", "--format", "json"], opts, prompt);
  }

  detectState(input: StateDetectionInput): AgentState {
    if (input.signal || (input.exitCode !== undefined && input.exitCode !== 0)) return "error";
    if (input.exitCode === 0) return "done";
    return "working";
  }

  /** A terminal opencode takes typed input; it has no command that messages it. */
  message(_request: MessageRequest): AdapterCommand | undefined {
    return undefined;
  }

  /** The text parts of the last assistant message `opencode run --format json` printed. */
  extractResult(input: ResultExtractionInput): string | undefined {
    const parts = runRecords(input.output).flatMap((record) => {
      if (record.type !== "text" || !isRecord(record.part)) return [];
      const text = textValue(record.part.text);
      return text === undefined ? [] : [{ message: textValue(record.part.messageID) ?? "", text }];
    });
    const last = parts.at(-1)?.message;
    const texts = parts.filter((part) => part.message === last).map((part) => part.text);
    return texts.length > 0 ? texts.join("") : textValue(input.output);
  }

  listModels(catalogue: ModelCatalogue): readonly HarnessModel[] {
    return catalogue.read("opencode", MODELS_ARGV).split(/\r?\n/).map((line) => line.trim()).filter((line) => MODEL_LINE.test(line)).map((spec) => ({ spec }));
  }
}

/** Shared opencode adapter instance for command wiring. */
export const opencodeAdapter = new OpencodeAdapter();
