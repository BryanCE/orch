/** Bend source for the facts file: literals, lists and defs, written the one way. */

/** A Bend string literal. */
export function bendString(text: string): string {
  return JSON.stringify(text);
}

/** A Bend natural number literal. */
export function bendNat(value: number): string {
  if (!Number.isSafeInteger(value) || value < 0) throw new Error(`not a natural number: ${value}`);
  return `${value}n`;
}

export function bendBool(value: boolean): string {
  return value ? "True{}" : "False{}";
}

/** A list literal, one item per line under a def body. */
export function bendList(items: readonly string[]): string {
  if (items.length === 0) return "  []";
  return ["  [", ...items.map((item) => `    ${item},`), "  ]"].join("\n");
}

/** A def with no parameters: `name() -> type`, returning `body`, a value already indented. */
export function bendDef(doc: string, name: string, type: string, body: string): string {
  return `# ${doc}\ndef ${name}() -> ${type}:\n${body}`;
}

/** One topic's facts, written to laws/<topic>Facts.bend beside the topic's model,
 *  laws/<topic>.bend, which the facts file imports under the topic's name. */
export interface FactsFile {
  topic: string;
  defs: string[];
  /** Imports past the topic's own model, for a topic whose rows name another model's terms. */
  imports?: string[];
}

/** The text of a facts file: a header naming its writer, its imports, then its defs. */
export function factsFileText(imports: readonly string[], defs: readonly string[]): string {
  const header = [
    "# Written by scripts/laws/facts.ts from the code. Never edit it: it is written again every run.",
    "import Base",
    ...imports,
  ].join("\n");
  return `${[header, ...defs].join("\n\n")}\n`;
}
