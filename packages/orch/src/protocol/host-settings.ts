import { z } from "zod";
import { HOST_SHELL } from "./enums.ts";

/** One configured host's connection settings. */
const PositiveInt = z.number().int().positive();
export const HOST_SETTINGS = z.strictObject({
  /** Where ssh connects: user@host, the host an IP, a tailnet name, or any name DNS resolves.
   *  orch reads no ~/.ssh/config, so an alias from one names nothing here. */
  dest: z.string().min(1),
  port: PositiveInt.optional(),
  /** Where orch is installed there: posix unless the host runs Windows, then wsl or windows. */
  shell: HOST_SHELL.optional(),
  /** ORCH_DIR on that host, when it is not the default there. */
  orch_dir: z.string().min(1).optional(),
}).meta({ id: "Host" });
export type HostSettings = z.infer<typeof HOST_SETTINGS>;
