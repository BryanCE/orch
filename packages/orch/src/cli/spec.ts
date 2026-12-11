import { CommandRefusal } from "../refusal.ts";
import type { CommandSpec } from "../protocol/cli.ts";

export interface ParsedFlags {
  /** True when a no-value flag was given. */
  has(name: string): boolean;
  /** The value of a one-value flag, or undefined when it was not given. */
  value(name: string): string | undefined;
  /** Every value of a many-value flag, in argv order. Empty when it was not given. */
  values(name: string): readonly string[];
}

export interface Invocation {
  /** The spec that matched, a subcommand's when one did. */
  readonly command: CommandSpec;
  /** The command words that led here: `["settings", "notify", "add"]`. */
  readonly path: readonly string[];
  readonly flags: ParsedFlags;
  readonly positional: readonly string[];
  /** Flags the spec did not declare, kept only under `openFlags`. A bare flag maps to `true`. */
  readonly undeclared: ReadonlyMap<string, string | true>;
}

/** An argv the spec refuses. A refusal like any other, so the CLI boundary turns it into an exit code. */
export class UsageError extends CommandRefusal {
  constructor(message: string) {
    super(message);
    this.name = "UsageError";
  }
}
