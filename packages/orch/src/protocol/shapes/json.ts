import { z } from "zod";

/** Any JSON value: null, a boolean, a number, a string, a list of JSON values, or an object of them. */
export type JsonValue = null | boolean | number | string | JsonValue[] | { [key: string]: JsonValue };

// Declared by hand, not with z.json(): its recursion then refers to JsonValue itself, so the
// document names every part of it.
export const JSON_VALUE: z.ZodType<JsonValue> = z
  .lazy(() => z.union([z.null(), z.boolean(), z.number(), z.string(), z.array(JSON_VALUE), z.record(z.string(), JSON_VALUE)]))
  .meta({ id: "JsonValue", description: "Any JSON value: null, a boolean, a number, a string, a list of JSON values, or an object of them." });

/** Whether a value is JSON: what JSON_VALUE admits. */
export function isJsonValue(value: unknown): value is JsonValue {
  return JSON_VALUE.safeParse(value).success;
}
