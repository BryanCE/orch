import { z } from "zod";
import { positiveInt } from "./shapes/text.ts";
import { HOST_SHELL } from "./enums.ts";

const PositiveInt = positiveInt;
export const HOST_SETTINGS = z.strictObject({
  dest: z.string().min(1).describe("The SSH destination as user@host, an IP address, a tailnet name, or a DNS name."),
  port: PositiveInt.optional().describe("The SSH port on the host."),
  shell: HOST_SHELL.optional(),
  orch_dir: z.string().min(1).optional().describe("The ORCH_DIR path on the host when it differs from that host's default."),
}).meta({ id: "Host", description: "Connection settings for one configured host." });
export type HostSettings = z.infer<typeof HOST_SETTINGS>;
