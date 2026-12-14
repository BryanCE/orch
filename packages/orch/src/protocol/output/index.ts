// What each verb writes for `--json`, by verb. A verb that prints a method's result unchanged has no
// entry: the method's result schema is its output.
import { z } from "zod";
import * as control from "./control.ts";
import * as daemon from "./daemon.ts";
import * as fleet from "./fleet.ts";
import * as lifecycle from "./lifecycle.ts";
import * as results from "./results.ts";
import * as settings from "./settings.ts";

const SUFFIX = "_OUTPUT";

/** `QUEUE_REAP_OUTPUT` as the words of its verb: `queue reap`. */
function verbOf(name: string): string {
  return name.slice(0, -SUFFIX.length).toLowerCase().replaceAll("_", " ");
}

/** Every output schema the files of this directory export, keyed by the words of its verb. */
export const CLI_OUTPUTS: Readonly<Record<string, z.ZodType>> = Object.fromEntries(
  [control, daemon, fleet, lifecycle, results, settings]
    .flatMap((outputs) => Object.entries(outputs))
    .filter((entry): entry is [string, z.ZodType] => entry[0].endsWith(SUFFIX) && entry[1] instanceof z.ZodType)
    .map(([name, schema]) => [verbOf(name), schema]),
);
