import { hostIdentity } from "../src/hosts/identity.ts";

/** The values only this machine and this session hold: its host id and every `*_SESSION_ID`. */
export function machineValues(environment: NodeJS.ProcessEnv = process.env): string[] {
  const sessions = Object.entries(environment).filter(([name, value]) => name.endsWith("_SESSION_ID") && value);
  return [hostIdentity().id, ...sessions.map(([, value]) => value ?? "")].filter((value) => value !== "");
}

/** The machine values a case file's text holds. */
export function machineValuesIn(text: string, values: readonly string[]): string[] {
  return values.filter((value) => text.includes(value));
}
