// The part of Claude Code's mods API this mod uses, typed as Claude's own declaration file states it
// (`.claude-plugin/types/claude-code/index.d.ts`, which the engine writes beside a mod it loads).
import type { JsonRecord } from "orch/core/types/core.ts";

/** The longest one `$.http` call may take, in milliseconds: Claude's own limit. */
export const HTTP_MAX_TIMEOUT_MS = 600_000;

export interface HttpInit {
  method?: string;
  headers?: Record<string, string>;
  body?: string;
  /** A Unix domain socket the request goes over in place of TCP. */
  socketPath?: string;
  timeoutMs?: number;
}

export interface HttpResponse {
  status: number;
  ok: boolean;
  text: string;
}

/** `{ drop }` when the prompt did not enter the session, with Claude's reason. */
export type PromptSubmitResult =
  | { text: string; drop?: undefined }
  | { drop: string; text?: undefined };

/** `$`: what a hook calls. */
export interface Engine {
  readonly env: { get(name: string): Promise<string | undefined> };
  readonly fs: { read(path: string): Promise<unknown> };
  readonly clock: { sleep(ms: number): Promise<void> };
  readonly http: { fetch(url: string, init?: HttpInit): Promise<HttpResponse> };
  readonly prompt: {
    /** `wait: false` lets the text enter the running turn; absent, it waits for idle. */
    submit(input: { text: string; asUser?: true; wait?: boolean }): Promise<PromptSubmitResult>;
  };
  readonly session: {
    id(): Promise<string>;
    cwd(): Promise<string>;
    model(): Promise<string>;
    info(): Promise<{ transcriptPath: string }>;
    /** Holds a headless run at its exit until `work` settles. */
    waitUntil(work: PromiseLike<unknown>, options?: { label?: string }): void;
  };
}

export interface SessionStartInput { cwd: string; isInteractive: boolean }

export interface SessionEndInput { reason: string; sessionId: string }

export interface PromptSubmitInput {
  text: string;
  /** Present when the prompt is a slash command. */
  command?: { name: string; args: string };
  origin: { kind: string };
}

export interface TurnUsage {
  input_tokens: number;
  output_tokens: number;
  cache_read_input_tokens: number;
  cache_creation_input_tokens: number;
}

export interface TurnCompleteInput {
  /** The assistant's final visible text of the turn, "" when it has none. */
  answer: string;
  reason: "answer" | "aborted" | "refusal" | "error";
  refusal?: { category: string | null; explanation: string | null };
  /** Absent on the main loop. */
  agentId?: string;
  usage?: TurnUsage;
}

/** One tool call: the tool's name, and its arguments beside it (`command` for Bash). */
export type ToolCallInput = JsonRecord & { tool: string };

interface Events {
  "session.start": [SessionStartInput, unknown];
  "session.end": [SessionEndInput, unknown];
  "prompt.submit": [PromptSubmitInput, PromptSubmitResult];
  "turn.complete": [TurnCompleteInput, unknown];
  "tool.call": [ToolCallInput, unknown];
}

type Hook<Input, Output> = ($: Engine, event: Input, next: (event: Input) => Promise<Output>) => Output | Promise<Output>;

export type On = <Name extends keyof Events>(event: Name, hook: Hook<Events[Name][0], Events[Name][1]>) => unknown;

/** The values of the fields the plugin manifest's `userConfig` declares, defaults filled in. */
export type PluginOptions = Readonly<Record<string, string | number | boolean | readonly string[]>>;
