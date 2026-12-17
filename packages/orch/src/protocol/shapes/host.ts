import { HOST_LINK_STATE, HOST_OS } from "../enums.ts";
import { isHostId, type HostId } from "../../types/host.ts";
import { z } from "zod";
import { SCHEMA_CHECKS } from "./text.ts";

export const HOST_ID = z.custom<HostId>(isHostId, SCHEMA_CHECKS.hostId.message).meta({ id: "HostId", type: "string", minLength: 1, "x-orch-id": true, "x-orch-check": SCHEMA_CHECKS.hostId.name, description: "A host id off the wire: checked here, a `HostId` from here on." });

export const HOST_IDENTITY = z.strictObject({ id: HOST_ID, name: z.string().describe("The name of the host, for people to read."), os: HOST_OS }).meta({ id: "HostIdentity", description: "A host as the store records it: its id, the name people read, its OS." });
/** Which machine a process runs on. The id is the OS's own machine id, hashed: two
 *  machines that share a hostname never merge, and the Windows and WSL sides of one
 *  box are two hosts, because each OS mints its own. The name is for people. */
export type HostIdentity = z.infer<typeof HOST_IDENTITY>;

/** This orchd's own host, built once at orchd's root and handed down; the machine is read the
 *  first time a part is asked for. `box` is the hosts whose
 *  processes the OS here answers for: this host, and from inside WSL the Windows side of the same
 *  machine, whose pids WSL reaches through interop. Every other host is somewhere else, reached
 *  over a link or not at all. */
export interface Here {
  readonly host: HostIdentity;
  readonly box: ReadonlySet<HostId>;
}

export const HOST_LINK = {
  command: ["host", "serve"],
  handshake: [
    { from: "dialer", sends: "RequestLine" },
    { from: "server", sends: "ReplyLine" },
  ],
} as const;

export const HOST_GREETING = z.strictObject({
  host: HOST_IDENTITY,
  commit: z.string().nullable().describe("The git commit the answering orch build was made from, or null when the build carries none."),
  version: z.string().describe("The version of the answering orch build."),
}).strict().meta({ id: "HostGreeting", description: "What the far end of a host link says first: which host it is, and which orch build answers there." });
/** What the far end of a host link says first: which host it is, and which orch build
 *  answers there. */
export type HostGreeting = z.infer<typeof HOST_GREETING>;

export const HOST_LINK_VIEW = z.strictObject({
  name: z.string().describe("The name the host is configured under."),
  dest: z.string().describe("The destination the link connects to."),
  state: HOST_LINK_STATE,
  hostId: HOST_ID.nullable(),
  greeting: HOST_GREETING.nullable(),
  reason: z.string().nullable().describe("Why the link is down or backing off, or null when it is up."),
  lastSeen: z.number().nullable().describe("When the host was last seen, as a Unix time in milliseconds, or null when it never was."),
  retryAt: z.number().nullable().describe("When the link retries next, as a Unix time in milliseconds, or null when no retry is waiting."),
  attempt: z.number().int().nullable().describe("The number of the link's current connection attempt, or null when none is running."),
}).meta({ id: "HostLinkView", description: "One configured host's link, as orchd reports it." });
/** One configured host's link, as orchd reports it. */
export type HostLinkView = z.infer<typeof HOST_LINK_VIEW>;

/** A viewer's terminal, in character cells. */
export const HOST_KEY = z.strictObject({
  line: z.string().min(1).describe("The known_hosts line that records this key."),
  fingerprint: z.string().describe("The fingerprint of the key, which a person compares before trusting the host."),
}).meta({ id: "HostKey", description: "One key a host presents: its known_hosts line, and the fingerprint a person compares." });
