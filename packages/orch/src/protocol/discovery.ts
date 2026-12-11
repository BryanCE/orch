import { z } from "zod";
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

/** `orchd.registration`: the one live orchd on this machine and the paths to dial it. */
export const DAEMON_REGISTRATION = z.object({
  orchDir: z.string().min(1),
  pid: z.number().int().positive(),
  startToken: z.string().min(1),
  osSide: HOST_OS,
  socket: z.string().min(1),
  token: z.string().min(1),
  port: z.string().min(1),
}).meta({ id: "DaemonRegistration" });
export type DaemonRegistrationRecord = z.infer<typeof DAEMON_REGISTRATION>;

/** `orchd.lock`: the orchd process that holds an orch dir. */
export const LOCK_RECORD = z.object({
  pid: z.number().int().positive(),
  codeHash: z.string(),
  startedAt: z.string(),
  startToken: z.string().optional(),
}).meta({ id: "LockRecord" });
export type LockRecord = z.infer<typeof LOCK_RECORD>;

/** `orchd.port`: the loopback TCP port, written as one decimal line. */
export const DAEMON_PORT = z.number().int().min(1).max(TCP_PORT_MAX).meta({ id: "DaemonPort" });
