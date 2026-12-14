import { z } from "zod";

/** Process status values the CLI assigns. */
export const EXIT_CODES = {
  success: { name: "success", code: 0, meaning: "The command completed successfully." },
  failure: { name: "failure", code: 1, meaning: "The command could not complete successfully." },
} as const;

/** How many values a flag takes: none (`--json`), one (`--tab api`), or many (`--file a --file b`). */
export const FLAG_ARITY = z.enum(["none", "one", "many"]).meta({ id: "FlagArity", description: "The number of values a flag takes: none, one, or many." });
export type FlagArity = z.infer<typeof FLAG_ARITY>;

export const FLAG_SPEC = z.strictObject({
  name: z.string().min(1).describe("The long spelling of the flag, including its dashes."),
  aliases: z.array(z.string().min(1)).readonly().optional().describe("Other spellings of the flag, including their dashes."),
  arity: FLAG_ARITY,
  placeholder: z.string().optional().describe("The value label shown after the flag in usage and help."),
  help: z.string().describe("The one-line explanation of the flag."),
}).strict().meta({ id: "FlagSpec", description: "One flag a command declares for parsing and help." });
export type FlagSpec = z.infer<typeof FLAG_SPEC>;

/** The block of the `orch help` map a command prints in. */
export const HELP_SECTION = z.enum(["observe", "dispatch", "collect", "queue", "review", "agents", "tabs", "maintenance"]).meta({ id: "HelpSection", description: "A section of the orch help map." });
export type HelpSection = z.infer<typeof HELP_SECTION>;

export const COMMAND_SPEC = z.strictObject({
  name: z.string().min(1).describe("The command name as it appears in the CLI."),
  aliases: z.array(z.string().min(1)).readonly().optional().describe("Other command spellings accepted by the CLI."),
  section: HELP_SECTION.optional(),
  args: z.string().optional().describe("The command's positional argument grammar shown in usage."),
  summary: z.string().describe("The one-line command summary shown in orch help."),
  flags: z.array(FLAG_SPEC).readonly().describe("The flags declared for this command."),
  get subcommands() { return z.array(COMMAND_SPEC).readonly().optional().describe("The commands nested under this command."); },
  /** A flag the spec does not declare is kept, not refused. `settings notify add` takes the sink's own fields. */
  openFlags: z.literal(true).optional().describe("Whether undeclared flags are accepted for this command."),
}).strict().meta({ id: "CommandSpec", description: "One CLI command with its flags and subcommands." });
export type CommandSpec = z.infer<typeof COMMAND_SPEC>;
