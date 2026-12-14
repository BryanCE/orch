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

/** The name a shape carries as a component of the protocol document. */
export interface ComponentName {
  readonly id: string;
  readonly description: string;
}

/** A tag literal as the end of a component id: `agent-closed` is `AgentClosed`. */
function tagName(literal: string): string {
  return literal.split(/[^A-Za-z0-9]+/).map((word) => `${word.slice(0, 1).toUpperCase()}${word.slice(1)}`).join("");
}

/** The union that named each arm it was given without an id. */
const armOwners = new WeakMap<UnionArm, string>();

/** A schema a tagged union can hold as an arm. */
type UnionArm = z.ZodType & z.core.$ZodTypeDiscriminable;

/** Give one arm of a union its component id, on the arm itself. An arm that carries an id of its own
 *  keeps it: a shape two unions share. Any other arm is named after the union and its own tag,
 *  `<union><Tag>`, and must say what it is with `.describe()`. */
function nameArm(tag: string, union: string, arm: UnionArm): void {
  const meta = z.globalRegistry.get(arm);
  const owner = armOwners.get(arm);
  if (owner !== undefined && owner !== union) throw new Error(`${union} and ${owner} share an arm: give the arm an id of its own`);
  if (typeof meta?.id === "string") return;
  if (!(arm instanceof z.ZodObject)) throw new Error(`${union}: an arm is not an object, so give it an id of its own`);
  const literal: unknown = arm.shape[tag];
  if (!(literal instanceof z.ZodLiteral)) throw new Error(`${union}: an arm has no literal \`${tag}\``);
  const [value] = literal.values;
  if (typeof value !== "string") throw new Error(`${union}: the \`${tag}\` of an arm is not text, so give the arm an id of its own`);
  const id = `${union}${tagName(value)}`;
  if (typeof meta?.description !== "string") throw new Error(`${id} has no description: .describe() the arm`);
  z.globalRegistry.add(arm, { ...meta, id });
  armOwners.set(arm, union);
}

/** A tagged union as a named component of the protocol, every arm a named component too, so a
 *  generator in any language names each arm by what it is and never by its place in the list. */
export function union<Arms extends readonly [UnionArm, ...UnionArm[]], Tag extends string>(tag: Tag, name: ComponentName, arms: Arms) {
  for (const arm of arms) nameArm(tag, name.id, arm);
  return z.discriminatedUnion(tag, arms).meta({ id: name.id, description: name.description });
}

/** A whole number above zero. */
export const positiveInt = z.number().int().positive();

export function namedId(idDescription: string, nameDescription: string) {
  return {
    id: z.string().describe(idDescription),
    name: z.string().describe(nameDescription),
  };
}

export const nonBlank = z.string().refine((value) => value.trim().length > 0, SCHEMA_CHECKS.nonBlank.message).meta({ "x-orch-check": SCHEMA_CHECKS.nonBlank.name });

export const optionalText = z.string().meta({ "x-orch-check": SCHEMA_CHECKS.emptyIsAbsent.name }).transform((value) => nonEmpty(value)).optional();
