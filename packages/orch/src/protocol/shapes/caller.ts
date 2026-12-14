import { ADAPTER_ID, LIVENESS_STATE } from "../enums.ts";
import { HOST_ID, HOST_IDENTITY } from "./host.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";

/** What a launched agent is: a lead has the tools that drive and watch other agents, a worker does not. */
/** The verbs that hold a stream open; `close --stream` kills any of them. */
export const CALLER_SESSION = z.strictObject({
  harnessId: z.string().describe("The id of the harness that runs the session."),
  sessionId: z.string().nullable().describe("The session token the harness reports for this process, or null when the harness reports none."),
  pid: z.number().int().nullable().describe("The process id of the harness session, or null when it is not known."),
}).meta({ id: "CallerSession", description: "The harness session this orch process runs inside, as that harness's adapter declares it." });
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

export const PROCESS_INSTANCE = z.strictObject({
  pid: z.number().int().positive().describe("The process id."),
  startToken: z.string().nullable().describe("A token that tells this process apart from a later one that reuses its pid, or null when none was read."),
}).meta({ id: "ProcessInstance", description: "A pid and its start token, meaningless without the host it runs on." });

export const HOSTED_PROCESS = PROCESS_INSTANCE.extend({ host: HOST_ID }).meta({ id: "HostedProcess", description: "One process instance on one host." });
/** One process instance on one host. */
export type HostedProcess = z.infer<typeof HOSTED_PROCESS>;

export const CALLER = z.strictObject({
  launch: z.string().nullable().describe("The id of the agent that launched this process, or null when orch did not launch it."),
  session: CALLER_SESSION.nullable(),
  pid: z.number().int().positive().describe("The process id of the calling process."),
}).meta({ id: "Caller", description: "What a calling process says about itself: the id it was launched with, the harness session it sits in, and its process id." });
/** What a calling process can say about itself with no store: the id it was
 *  launched with, the harness session it sits in, and the process it is. orchd
 *  resolves these to an agent; the CLI never does. */
export type CallerCredential = z.infer<typeof CALLER>;

export const STORED_IDENTITY = z.strictObject({
  process: z.strictObject({
    pid: z.number().int().describe("The process id the caller's row is keyed on."),
    startToken: z.string().nullable().describe("A token that tells this process apart from a later one that reuses its pid, or null when none was read."),
    since: z.number().describe("When orchd first saw this process, as a Unix time in milliseconds."),
    host: HOST_IDENTITY.nullable(),
    liveness: LIVENESS_STATE,
  }).meta({ id: "StoredProcess", description: "The process orchd has on record for a caller: its pid, start token, host and liveness." }).nullable().describe("The caller's process, or null when none is stored."),
  sessionToken: z.string().nullable().describe("The session token orchd matches the caller's session against, or null when none is stored."),
  claimedAt: z.number().nullable().describe("When the caller's session was claimed, as a Unix time in milliseconds, or null when it was not."),
}).meta({ id: "StoredIdentity", description: "What orchd stored when it registered the caller's row: the process it keys liveness and token-less identity on, and the session token it matches." });

/** Fields on every governed write. `callDaemon` sends `caller`; orchd stamps the actor fields from it before the handler runs (`stampGovernance`); `governWrite` reads them. */
export const GOVERNANCE = z.strictObject({
  caller: CALLER.optional(),
  actor: z.string().min(1).optional().describe("The id of the agent making the write, stamped by orchd from the caller's credential."),
  actorSpace: z.string().optional().describe("The space the acting agent sits in, when it sits in one."),
  actorIsOperator: z.boolean().optional().describe("Whether the acting caller is the operator."),
  steal: z.boolean().optional().describe("Whether the write takes over an agent another actor holds. Only the operator may steal."),
  crossSpace: z.boolean().optional().describe("Whether the write reaches across spaces. Only the operator may."),
}).meta({ id: "Governance", description: "The fields every governed write carries: who is acting, and whether the operator overrides a rule." });

export type Governance = z.infer<typeof GOVERNANCE>;

export const WORKER_CALLER_CONTEXT = z.strictObject({
  maySpawn: z.boolean().describe("Whether the agent may spawn other agents."),
  cwd: z.string().optional().describe("The agent's own directory: `{cwd}` and `{wincwd}` in a verify command become it."),
  worktreeBranch: z.string().optional().describe("The worktree branch the agent runs on: only what it commits there reaches review."),
  /** The spawner's link is live and will accept a peer write. Default false: orch
   *  never instructs a reply it has not established the worker can actually deliver. */
  spawnerRepliable: z.boolean().optional().describe("Whether the spawner's link is live and will accept a peer write."),
}).meta({ id: "WorkerCallerContext", description: "The header context a caller sends with work: where the agent sits and what its spawner can do. The rules are its project's, and orchd adds them on the agent's host." });
/** The header context a caller sends with work: where the agent sits and what its spawner can
 *  do. The rules are its project's, and orchd adds them on the agent's host. */
export type WorkerCallerContext = z.infer<typeof WORKER_CALLER_CONTEXT>;

export const WORKER_REQUEST = z.strictObject({ harness: ADAPTER_ID.nullable(), context: WORKER_CALLER_CONTEXT }).meta({ id: "WorkerRequest", description: "Work wrapped in the worker header for that harness and context. orchd adds the rules of the agent's project where the agent runs." });
/** Work to wrap in the worker header for one harness, with the caller's context. orchd adds the
 *  rules of the agent's project where the agent runs. */
export type WorkerRequest = z.infer<typeof WORKER_REQUEST>;

export const SESSION_CLAIM = z.strictObject({
  token: z.string().describe("The daemon token the caller read from its orch directory."),
  pid: z.number().int().positive().describe("The process id of the harness session the caller sits in."),
  sessionToken: z.string().nullish().describe("The session token the harness reports for the caller, or null or absent when it reports none."),
  harness: z.string().describe("The id of the harness the caller runs under."),
  cwd: z.string().describe("The directory the caller runs in."),
  label: z.string().optional().describe("A name the caller gives itself, for people to read."),
  space: z.string().nullish().describe("The space the caller sits in, or null or absent when it sits in none."),
  plexerEnv: z.record(z.string(), z.string()).describe("The plexer env vars set in the caller's environment, raw. orchd runs plexer detection over them; the caller never probes a plexer itself."),
}).meta({ id: "SessionClaim", description: "What a caller presents to register its session with orchd." });

export type SessionClaim = z.infer<typeof SESSION_CLAIM>;

export const TARGET_REQUEST = GOVERNANCE.extend({ target: nonBlank.describe("The target the request is about.") }).meta({ id: "TargetRequest", description: "A governed request about one target." });

export const RENAME_REQUEST = TARGET_REQUEST.extend({ name: nonBlank.describe("The new name the target is given.") }).meta({ id: "RenameRequest", description: "A governed request that gives one target a new name." });
