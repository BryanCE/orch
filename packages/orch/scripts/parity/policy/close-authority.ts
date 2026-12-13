import { call, printCalls } from "../calls.ts";
import { callerAuthority } from "../../../src/policy/close-authority.ts";
import type { SelfIdentity } from "../../../src/types/core.ts";
import type { CallerKind } from "../../../src/types/policy.ts";

const self: SelfIdentity = { id: "agent-child" };
const calls = [
  call("callerAuthority", callerAuthority, "operator" satisfies CallerKind, null),
  call("callerAuthority", callerAuthority, "agent" satisfies CallerKind, null),
  call("callerAuthority", callerAuthority, "session" satisfies CallerKind, self),
];
printCalls(calls);
