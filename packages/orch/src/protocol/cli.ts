import { z } from "zod";

/** How many values a flag takes: none (`--json`), one (`--tab api`), or many (`--file a --file b`). */
export const FLAG_ARITY = z.enum(["none", "one", "many"]).meta({ id: "FlagArity" });
export type FlagArity = z.infer<typeof FLAG_ARITY>;

/** One flag a command declares. The parser and `orch help` both read it. */
export const FLAG_SPEC = z.object({
  /** The long form, with dashes: `--json`. */
  name: z.string().min(1),
  /** Other spellings, with their dashes: `-y` for `--yes`. */
  aliases: z.array(z.string().min(1)).readonly().optional(),
  arity: FLAG_ARITY,
  /** Shown after the name in usage and the flag table: `<label>`. Required when the flag takes a value. */
  placeholder: z.string().optional(),
  /** One line. */
  help: z.string(),
}).strict().meta({ id: "FlagSpec" });
export type FlagSpec = z.infer<typeof FLAG_SPEC>;

/** The block of the `orch help` map a command prints in. */
export const HELP_SECTION = z.enum(["observe", "dispatch", "collect", "queue", "review", "agents", "tabs", "maintenance"]).meta({ id: "HelpSection" });
export type HelpSection = z.infer<typeof HELP_SECTION>;

/** One command of the CLI, with its flags and subcommands: the table every orch CLI parses its argv with. */
export const COMMAND_SPEC = z.object({
  name: z.string().min(1),
  aliases: z.array(z.string().min(1)).readonly().optional(),
  /** The block of the `orch help` map this command prints in. A subcommand has none. */
  section: HELP_SECTION.optional(),
  /**
   * The positional grammar after the command words: `<target>... | --all`. A flag named here is not
   * repeated in the usage line. Omitted on a parent, it is its subcommand words: `<add|list>`.
   */
  args: z.string().optional(),
  /** The one line the `orch help` map prints. */
  summary: z.string(),
  flags: z.array(FLAG_SPEC).readonly(),
  get subcommands() { return z.array(COMMAND_SPEC).readonly().optional(); },
  /** A flag the spec does not declare is kept, not refused. `settings notify add` takes the sink's own fields. */
  openFlags: z.literal(true).optional(),
}).strict().meta({ id: "CommandSpec" });
export type CommandSpec = z.infer<typeof COMMAND_SPEC>;
