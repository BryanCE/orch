import { isRecord } from "../util.ts";

export { die } from "../refusal.ts";

export function resultText(value: unknown): string | undefined {
  return isRecord(value) && typeof value.text === "string" ? value.text : undefined;
}
