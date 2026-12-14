import { z } from "zod";
import { positiveInt } from "./shapes/text.ts";
import { HOST_OS } from "./enums.ts";

/** Where an orch dir is when `ORCH_DIR` names none: `directory` under the user's home. */
export const ORCH_HOME = { env: "ORCH_DIR", directory: ".orch" } as const;

/** The one address orchd listens on and its clients dial over TCP: this machine's loopback. */
export const LOOPBACK_HOST = "127.0.0.1";

/** Largest port number in the TCP protocol. */
const TCP_PORT_MAX = 65535;

/** The files orchd writes: `registration` in the machine's discovery directory, the rest in the orch dir. */
export const DAEMON_FILES = {
  registration: "orchd.registration",
  lock: "orchd.lock",
  socket: "orchd.sock",
  port: "orchd.port",
  token: "orchd.token",
} as const;

/** The store: the SQLite file in the orch dir that holds every agent, lease, task and run. */
export const STORE_FILE = "orch.db";

/** `orchd.registration`: the one live orchd on this machine and the paths to dial it. */
export const DAEMON_REGISTRATION = z.strictObject({
  orchDir: z.string().min(1).describe("The orch directory served by this daemon."),
  pid: positiveInt.describe("The daemon process ID."),
  startToken: z.string().min(1).describe("The token identifying this process start."),
  osSide: HOST_OS,
  socket: z.string().min(1).describe("The Unix socket path clients use to reach the daemon."),
  token: z.string().min(1).describe("The authentication token clients send to the daemon."),
  port: z.string().min(1).describe("The loopback TCP port clients use to reach the daemon."),
}).meta({ id: "DaemonRegistration", description: "The live orchd registration and paths clients use to reach it." });
export type DaemonRegistrationRecord = z.infer<typeof DAEMON_REGISTRATION>;

/** `orchd.lock`: the orchd process that holds an orch dir. */
export const LOCK_RECORD = z.strictObject({
  pid: positiveInt.describe("The process ID holding the orch directory."),
  codeHash: z.string().describe("The hash of the orchd code running in this process."),
  entrypoint: z.string().min(1).describe("The orchd file this process runs: the file codeHash is the hash of."),
  startedAt: z.string().describe("The time this process started."),
  startToken: z.string().optional().describe("The token identifying this process start."),
}).meta({ id: "LockRecord", description: "The orchd process holding an orch directory." });
export type LockRecord = z.infer<typeof LOCK_RECORD>;

/** `orchd.port`: the loopback TCP port, written as one decimal line. */
export const DAEMON_PORT = z.number().int().min(1).max(TCP_PORT_MAX).meta({ id: "DaemonPort", description: "The valid loopback TCP port for orchd." });
