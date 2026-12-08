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
  readonly process: { hookEnv(): Promise<Record<string, string>> };
  readonly fs: { read(path: string): Promise<unknown> };
  readonly clock: { sleep(ms: number): Promise<void> };
  readonly http: { fetch(url: string, init?: HttpInit): Promise<HttpResponse> };
  readonly prompt: {
    /** `wait: false` lets the text enter the running turn; absent, it waits for idle. */
    submit(input: { text: string; asUser?: true; wait?: boolean }): Promise<PromptSubmitResult>;
  };
  readonly turn: { abort(input: { turnId: string }): Promise<void> };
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

export interface TurnStartInput { text: string; turnId: string; agentId?: string }

/** Claude tells the person something: `notification_type` says what, `message` is the text it shows. */
export interface NotificationInput {
  message: string;
  title?: string;
  notification_type: string;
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

/** The main loop stops: the background work and the crons in flight, each of which wakes the session later. */
export interface StopInput {
  background_tasks?: readonly unknown[];
  session_crons?: readonly unknown[];
}

/** One tool call: the tool's name, and its arguments beside it (`command` for Bash). */
export type ToolCallInput = JsonRecord & { tool: string };

export type ToolCallResult = { deny: string } | { result: unknown };
export interface PermissionRequestInput {
  tool_name: string;
  tool_input: unknown;
  permission_suggestions?: readonly unknown[];
}
export type PermissionDecision = { behavior: "allow"; updatedPermissions?: readonly unknown[] } | { behavior: "deny"; message?: string };
export interface PermissionRequestResult { decision?: PermissionDecision }

export interface Events {
  "session.start": [SessionStartInput, unknown];
  "session.end": [SessionEndInput, unknown];
  "classic.Notification": [NotificationInput, unknown];
  "turn.start": [TurnStartInput, unknown];
  "prompt.submit": [PromptSubmitInput, PromptSubmitResult];
  "turn.complete": [TurnCompleteInput, unknown];
  "classic.Stop": [StopInput, unknown];
  "tool.call": [ToolCallInput, ToolCallResult];
  "classic.PermissionRequest": [PermissionRequestInput, PermissionRequestResult];
}

export type Hook<Input, Output> = ($: Engine, event: Input, next: ((event: Input) => Promise<Output>) & { readonly called: boolean; readonly signal: { readonly aborted: boolean } }) => Output | Promise<Output>;

export interface TurnStepInput {
  turnId: string;
  index: number;
  model: string;
  effort?: "low" | "medium" | "high" | "xhigh" | "max" | number;
  messageCount: number;
  agentId?: string;
}

/** The hook `on("*")` takes: it runs on every event, so `event` is unknown and `next.event` names it. */
export type AnyEventHook = ($: Engine, event: unknown, next: ((event: unknown) => Promise<unknown>) & { readonly event: string }) => unknown;

export type Hooks = { [Name in keyof Events]: Hook<Events[Name][0], Events[Name][1]> } & {
  "*": AnyEventHook;
  "turn.step": ($: Engine, event: TurnStepInput, next: (event: TurnStepInput) => AsyncGenerator<unknown, unknown>) => AsyncGenerator<unknown, unknown>;
};
export interface Registration<F> { readonly catch: (handler: F) => void }
export type On = <Name extends keyof Hooks>(event: Name, hook: Hooks[Name]) => Registration<Hooks[Name]>;

/** The values of the fields the plugin manifest's `userConfig` declares, defaults filled in. */
export type PluginOptions = Readonly<Record<string, string | number | boolean | readonly string[]>>;
