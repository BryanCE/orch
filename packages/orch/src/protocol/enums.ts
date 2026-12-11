import { z } from "zod";
import { ADAPTER_IDS } from "../types/adapter.ts";
import { AGENT_STATES } from "../agent-state.ts";
import { THINKING_LEVELS, ROLES, CALLER_KINDS } from "../types/policy.ts";
import { TASK_STATES } from "../types/queue.ts";
import { SIGNER_KINDS, KEY_ALGORITHMS, GRANT_KINDS } from "../types/store.ts";
import { MAIL_DELIVERIES, NOTIFY_STATES, NOTIFICATION_POSITIONS, UPDATE_CHANNELS } from "../types/settings.ts";
import { BACKEND_IDS, TILE_FIRST_SPLITS } from "../types/backend.ts";
import { WORKTREE_PROVIDER_IDS, WORKTREE_LANDINGS } from "../types/worktree.ts";
import { ORCH_RUNTIMES } from "../runtimes.ts";
import { FORM_IDS } from "../types/form.ts";
import { DELIVERY_ACKS } from "../types/control.ts";
import { HOST_OS_VALUES, HOST_SHELLS, HOST_LINK_STATES, SIGNAL_OUTCOMES } from "../types/host.ts";
import { LIVENESS } from "../types/presence.ts";
import { LOG_LEVELS } from "../types/core.ts";
import { CHECK_STATUSES } from "../types/doctor.ts";
import { RESULT_SOURCES } from "../types/agent-read.ts";
import { GUARD_REFUSAL_CODES } from "../grants/refusal.ts";
import { QUESTION_OPTION_KINDS } from "../types/question.ts";
import { COUNCIL_STOPS, COUNCIL_CONTEXTS } from "../types/council.ts";

/** Each value list the wire or the settings carry, as its one zod enum and its one name. */
export const ADAPTER_ID = z.enum(ADAPTER_IDS).meta({ id: "AdapterId" });
export const AGENT_STATE = z.enum(AGENT_STATES).meta({ id: "AgentState" });
/** A state an agent moves into on a transition event: every state but `asking`, which has its own event. */
export const TRANSITION_STATE = AGENT_STATE.exclude(["asking"]).meta({ id: "TransitionState" });
export const THINKING_LEVEL = z.enum(THINKING_LEVELS).meta({ id: "ThinkingLevel" });
export const ROLE = z.enum(ROLES).meta({ id: "Role" });
export const TASK_STATE = z.enum(TASK_STATES).meta({ id: "TaskState" });
export const SIGNER_KIND = z.enum(SIGNER_KINDS).meta({ id: "SignerKind" });
export const KEY_ALGORITHM = z.enum(KEY_ALGORITHMS).meta({ id: "KeyAlgorithm" });
export const GRANT_KIND = z.enum(GRANT_KINDS).meta({ id: "GrantKind" });
export const MAIL_DELIVERY = z.enum(MAIL_DELIVERIES).meta({ id: "MailDelivery" });
export const BACKEND_ID = z.enum(BACKEND_IDS).meta({ id: "BackendId" });
export const WORKTREE_PROVIDER = z.enum(WORKTREE_PROVIDER_IDS).meta({ id: "WorktreeProvider" });
export const ORCH_RUNTIME = z.enum(ORCH_RUNTIMES).meta({ id: "OrchRuntime" });
export const FORM_ID = z.enum(FORM_IDS).meta({ id: "FormId" });
export const DELIVERY_ACK = z.enum(DELIVERY_ACKS).meta({ id: "DeliveryAck" });
export const HOST_OS = z.enum(HOST_OS_VALUES).meta({ id: "HostOs" });
const AGENT_ROLES = ["lead", "worker"] as const;
export const AGENT_ROLE = z.enum(AGENT_ROLES).meta({ id: "AgentRole" });
const STREAM_VERBS = ["events", "monitor"] as const;
export const STREAM_VERB = z.enum(STREAM_VERBS).meta({ id: "StreamVerb" });
const RPC_ERROR_CODES = [
  "INVALID_REQUEST", "INVALID_PARAMS", "METHOD_NOT_FOUND", "HANDLER_ERROR",
  "UNKNOWN_AGENT", "IDENTITY_REQUIRED", "IDENTITY_UNAVAILABLE", "RPC_ERROR", "MONITOR_ARMED",
] as const;
export const RPC_ERROR_CODE = z.enum(RPC_ERROR_CODES).meta({ id: "ErrorCode" });
/** A human's ruling on a grant request. */
export const GRANT_DECISION = z.enum(["approve", "deny"]).meta({ id: "GrantDecision" });
export const CALLER_KIND = z.enum(CALLER_KINDS).meta({ id: "CallerKind" });
export type StreamVerb = z.infer<typeof STREAM_VERB>;
export type RpcErrorCode = z.infer<typeof RPC_ERROR_CODE>;
export const LIVENESS_STATE = z.enum(LIVENESS).meta({ id: "Liveness" });
export const SIGNAL_OUTCOME = z.enum(SIGNAL_OUTCOMES).meta({ id: "SignalOutcome" });
export const HOST_LINK_STATE = z.enum(HOST_LINK_STATES).meta({ id: "HostLinkState" });
export const HOST_SHELL = z.enum(HOST_SHELLS).meta({ id: "HostShell" });
export const LOG_LEVEL = z.enum(LOG_LEVELS).meta({ id: "LogLevel" });
export const CHECK_STATUS = z.enum(CHECK_STATUSES).meta({ id: "CheckStatus" });
export const WORKTREE_LANDING = z.enum(WORKTREE_LANDINGS).meta({ id: "WorktreeLanding" });
export const RESULT_SOURCE = z.enum(RESULT_SOURCES).meta({ id: "ResultSource" });
export const GUARD_REFUSAL_CODE = z.enum(GUARD_REFUSAL_CODES).meta({ id: "GuardRefusalCode" });
export const QUESTION_OPTION_KIND = z.enum(QUESTION_OPTION_KINDS).meta({ id: "QuestionOptionKind" });
export const NOTIFY_STATE = z.enum(NOTIFY_STATES).meta({ id: "NotifyState" });
export const NOTIFICATION_POSITION = z.enum(NOTIFICATION_POSITIONS).meta({ id: "NotificationPosition" });
export const UPDATE_CHANNEL = z.enum(UPDATE_CHANNELS).meta({ id: "UpdateChannel" });
export const TILE_FIRST_SPLIT = z.enum(TILE_FIRST_SPLITS).meta({ id: "TileFirstSplit" });
export const COUNCIL_STOP_KIND = z.enum(COUNCIL_STOPS).meta({ id: "CouncilStopKind" });
export const COUNCIL_CONTEXT = z.enum(COUNCIL_CONTEXTS).meta({ id: "CouncilContext" });
