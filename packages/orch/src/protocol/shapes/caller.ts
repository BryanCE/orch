import { ADAPTER_ID, LIVENESS_STATE } from "../enums.ts";
import { HOST_ID, HOST_IDENTITY } from "./host.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";

/** What a launched agent is: a lead has the tools that drive and watch other agents, a worker does not. */
/** The verbs that hold a stream open; `close --stream` kills any of them. */
export const CALLER_SESSION = z.object({ harnessId: z.string(), sessionId: z.string().nullable(), pid: z.number().int().nullable() }).meta({ id: "CallerSession" });
/**
 * Who this process is, as ONE answer for the whole CLI.
 *
 * Identity is the minted id and nothing else. Where the process runs
 * — plexer, space, pane handle, cwd — is ENVIRONMENT: recorded on its own rows
 * beside the agent, never consulted to work out who someone is. Asking the plexer
 * "who am I" is what produced `<backend>~<workspace>~operator`, an id that named
 * an environment and matched no stored record, so orch refused its own fleet.
 *
 * Orch mints exactly once, in `register-session`. Everything here READS that record.
 */
/**
 * The harness session this `orch` process runs inside, as that harness's OWN
 * adapter declares it. Orch names no harness here (Rule 9): an adapter that
 * exports a session token owns the env vocabulary, one that declares none has
 * no session identity, and adding a harness edits zero files outside its adapter.
 *
 * This is ENVIRONMENT — where the caller is running. The only identity it yields
 * is the session token used to look up the id orch already minted.
 */
export type CallerSession = z.infer<typeof CALLER_SESSION>;
/** What a caller says about itself with no store; orchd resolves it to an agent. */

/** A pid and its start token, meaningless without the host it runs on. */
export const PROCESS_INSTANCE = z.object({ pid: z.number().int().positive(), startToken: z.string().nullable() }).meta({ id: "ProcessInstance" });

/** One process instance on one host. */
export const HOSTED_PROCESS = PROCESS_INSTANCE.extend({ host: HOST_ID }).meta({ id: "HostedProcess" });
/** One process instance on one host. */
export type HostedProcess = z.infer<typeof HOSTED_PROCESS>;

export const CALLER = z.object({
  launch: z.string().nullable(),
  session: CALLER_SESSION.nullable(),
  pid: z.number().int().positive(),
}).meta({ id: "Caller" });
/** What a calling process can say about itself with no store: the id it was
 *  launched with, the harness session it sits in, and the process it is. orchd
 *  resolves these to an agent; the CLI never does. */
export type CallerCredential = z.infer<typeof CALLER>;

/** What orchd stored when it registered the caller's row: the process it keys
 *  liveness and token-less identity on, and the session token it matches. */
export const STORED_IDENTITY = z.object({
  process: z.object({
    pid: z.number().int(),
    startToken: z.string().nullable(),
    since: z.number(),
    host: HOST_IDENTITY.nullable(),
    liveness: LIVENESS_STATE,
  }).nullable(),
  sessionToken: z.string().nullable(),
  claimedAt: z.number().nullable(),
}).meta({ id: "StoredIdentity" });

/** Fields on every governed write. `callDaemon` sends `caller`; orchd stamps the actor fields from it before the handler runs (`stampGovernance`); `governWrite` reads them. */
export const GOVERNANCE = z.object({
  caller: CALLER.optional(),
  actor: z.string().min(1).optional(),
  actorSpace: z.string().optional(),
  actorIsOperator: z.boolean().optional(),
  steal: z.boolean().optional(),
  crossSpace: z.boolean().optional(),
}).meta({ id: "Governance" });

export type Governance = z.infer<typeof GOVERNANCE>;

/** The header context a caller sends with work: where the agent sits and what its spawner can
 *  do. The rules are its project's, and orchd adds them on the agent's host. */
export const WORKER_CALLER_CONTEXT = z.object({
  maySpawn: z.boolean(),
  /** The agent's own directory: `{cwd}` and `{wincwd}` in a verify command become it. */
  cwd: z.string().optional(),
  /** The worktree branch the agent runs on: only what it commits there reaches review. */
  worktreeBranch: z.string().optional(),
  /** The spawner's link is live and will accept a peer write. Default false: orch
   *  never instructs a reply it has not established the worker can actually deliver. */
  spawnerRepliable: z.boolean().optional(),
}).meta({ id: "WorkerCallerContext" });
/** The header context a caller sends with work: where the agent sits and what its spawner can
 *  do. The rules are its project's, and orchd adds them on the agent's host. */
export type WorkerCallerContext = z.infer<typeof WORKER_CALLER_CONTEXT>;

/** Work wrapped in the worker header for that harness and context. orchd adds the rules of
 *  the agent's project where the agent runs. */
export const WORKER_REQUEST = z.object({ harness: ADAPTER_ID.nullable(), context: WORKER_CALLER_CONTEXT }).meta({ id: "WorkerRequest" });
/** Work to wrap in the worker header for one harness, with the caller's context. orchd adds the
 *  rules of the agent's project where the agent runs. */
export type WorkerRequest = z.infer<typeof WORKER_REQUEST>;

export const SESSION_CLAIM = z.object({
  token: z.string(),
  pid: z.number().int().positive(),
  sessionToken: z.string().nullish(),
  harness: z.string(),
  cwd: z.string(),
  label: z.string().optional(),
  space: z.string().nullish(),
  /** The plexer env vars set in the caller's environment, raw. orchd runs plexer
   *  detection over them; the caller never probes a plexer itself. */
  plexerEnv: z.record(z.string(), z.string()),
}).meta({ id: "SessionClaim" });

export type SessionClaim = z.infer<typeof SESSION_CLAIM>;

/** A governed request about one target. */
export const TARGET_REQUEST = GOVERNANCE.extend({ target: nonBlank }).meta({ id: "TargetRequest" });

/** A governed request that gives one target a new name. */
export const RENAME_REQUEST = TARGET_REQUEST.extend({ name: nonBlank }).meta({ id: "RenameRequest" });
