import { z } from "zod";
import { NotifyEntrySchema } from "../../settings/schema.ts";
import { ADAPTER_ID } from "../enums.ts";

const SETTING_PROVENANCE = z.strictObject({
  value: z.unknown().describe("The configured value, or null when none is configured."),
  source: z.enum(["project", "global", "default", "invalid"]).describe("Where the value comes from."),
  agentWritable: z.boolean().describe("Whether an agent may write the setting."),
}).meta({ id: "SettingProvenance", description: "A setting value with its source and write permission." });

export const SETTINGS_OUTPUT = z.record(z.string(), SETTING_PROVENANCE).meta({ id: "SettingsOutput", description: "The settings values with provenance, including the project file state." });
const [FIRST_NOTIFY_VARIANT, ...OTHER_NOTIFY_VARIANTS] = NotifyEntrySchema.options.map((entry) => {
  const sink = entry.shape.id.value;
  return entry.extend({
    id: entry.shape.id.describe(`The notification sink identifier: ${sink}.`),
    on: entry.shape.on.describe("The agent states that trigger this notification sink, when configured."),
  }).meta({ id: `SettingsNotify${sink[0]?.toUpperCase()}${sink.slice(1)}Output`, description: `The configured ${sink} notification sink.` });
});
if (FIRST_NOTIFY_VARIANT === undefined) throw new Error("the settings schema declares no notify sink");
export const SETTINGS_NOTIFY_OUTPUT = z.array(z.discriminatedUnion("id", [FIRST_NOTIFY_VARIANT, ...OTHER_NOTIFY_VARIANTS])).meta({ id: "SettingsNotifyOutput", description: "The configured notification sinks." });
export const COUNCIL_CLOSE_OUTPUT = z.strictObject({
  council: z.string().describe("The council name."),
  closed: z.array(z.string()).describe("The council members that were closed."),
}).meta({ id: "CouncilCloseOutput", description: "The council and members closed by the command." });

const MODEL_ROW_OUTPUT = z.strictObject({
  index: z.number().int().describe("The model's position in the displayed list."),
  spec: z.string().describe("The model specification."),
  label: z.string().optional().describe("The model label, when supplied."),
  default: z.boolean().describe("Whether this is the configured default model."),
  preferred: z.boolean().describe("Whether this model is on the preferred list."),
}).meta({ id: "ModelsRowOutput", description: "A model offered by one harness." });
const MODEL_HARNESS_OUTPUT = z.strictObject({
  id: ADAPTER_ID.describe("The harness identifier."),
  default: z.string().optional().describe("The configured default model, when present."),
  preferred: z.array(z.string()).describe("The harness's preferred model specifications."),
  models: z.array(MODEL_ROW_OUTPUT).describe("The models offered by the harness."),
}).meta({ id: "ModelsHarnessOutput", description: "One harness and its available models." });
export const MODELS_OUTPUT = z.strictObject({
  harnesses: z.array(MODEL_HARNESS_OUTPUT).describe("The harness model catalogues."),
}).meta({ id: "ModelsOutput", description: "The model catalogues grouped by harness." });
