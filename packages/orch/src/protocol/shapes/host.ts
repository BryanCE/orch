import { HOST_LINK_STATE, HOST_OS } from "../enums.ts";
import { isHostId, type HostId } from "../../types/host.ts";
import { z } from "zod";

/** A host id off the wire: checked here, a `HostId` from here on. */
export const HOST_ID = z.custom<HostId>(isHostId, "must be a host id").meta({ id: "HostId", type: "string", minLength: 1 });

/** A host as the store records it: its id, the name people read, its OS. */
export const HOST_IDENTITY = z.object({ id: HOST_ID, name: z.string(), os: HOST_OS }).meta({ id: "HostIdentity" });
/** Which machine a process runs on. The id is the OS's own machine id, hashed: two
 *  machines that share a hostname never merge, and the Windows and WSL sides of one
 *  box are two hosts, because each OS mints its own. The name is for people. */
export type HostIdentity = z.infer<typeof HOST_IDENTITY>;

export const HOST_GREETING = z.object({ host: HOST_IDENTITY, commit: z.string().nullable(), version: z.string() }).strict().meta({ id: "HostGreeting" });
/** What the far end of a host link says first: which host it is, and which orch build
 *  answers there. */
export type HostGreeting = z.infer<typeof HOST_GREETING>;

export const HOST_LINK_VIEW = z.object({
  name: z.string(),
  dest: z.string(),
  state: HOST_LINK_STATE,
  hostId: HOST_ID.nullable(),
  greeting: HOST_GREETING.nullable(),
  reason: z.string().nullable(),
  lastSeen: z.number().nullable(),
  retryAt: z.number().nullable(),
  attempt: z.number().int().nullable(),
}).meta({ id: "HostLinkView" });
/** One configured host's link, as orchd reports it. */
export type HostLinkView = z.infer<typeof HOST_LINK_VIEW>;

/** A viewer's terminal, in character cells. */
/** One key a host presents: its known_hosts line, and the fingerprint a person compares. */
export const HOST_KEY = z.object({ line: z.string().min(1), fingerprint: z.string() }).meta({ id: "HostKey" });
