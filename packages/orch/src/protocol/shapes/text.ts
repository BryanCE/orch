import { z } from "zod";
import { nonEmpty } from "../../text.ts";

/** The checks a JSON Schema cannot state, by the name the protocol document carries for each under
 *  `x-orch-check`, so a reader in another language runs the same check and gives the same message. */
export const SCHEMA_CHECKS = {
  nonBlank: { name: "non-blank", message: "must not be blank" },
  emptyIsAbsent: { name: "empty-is-absent" },
  hostId: { name: "host-id", message: "must be a host id" },
} as const;

/** One arm of a kind-discriminated union: `kind` is the literal, described, then the arm's own fields. */
export function variant<K extends string, S extends z.ZodRawShape>(kind: K, description: string, shape: S) {
  return z.strictObject({ kind: z.literal(kind).describe(description), ...shape });
}

export function namedId(idDescription: string, nameDescription: string) {
  return {
    id: z.string().describe(idDescription),
    name: z.string().describe(nameDescription),
  };
}

export const nonBlank = z.string().refine((value) => value.trim().length > 0, SCHEMA_CHECKS.nonBlank.message).meta({ "x-orch-check": SCHEMA_CHECKS.nonBlank.name });

export const optionalText = z.string().meta({ "x-orch-check": SCHEMA_CHECKS.emptyIsAbsent.name }).transform((value) => nonEmpty(value)).optional();
