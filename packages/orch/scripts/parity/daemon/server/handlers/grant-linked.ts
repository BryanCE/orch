#!/usr/bin/env bun
/** Records linked grant handlers refusing requests without a peer.
 * SKIP: listGrantsEverywhere, decideGrantAnywhere, challengeGrantAnywhere and approveSignedAnywhere need a linked-host peer.
 */
import { peerGrant, peerGrants } from "../../../../../src/daemon/server/handlers/grant-linked.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

const { orchDir } = seededState();
printCalls([
  call("peerGrants", () => peerGrants(orchDir, {})),
  call("peerGrant", (params: ParamsOf<"peer-grant">) => peerGrant(orchDir, params, {}, 100), { id: "request-1", decided: { decision: "deny" } }),
]);
