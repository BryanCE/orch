import type { Prompter } from "../../src/setup/io.ts";

/** One question a recording prompter was asked. */
export interface Asked {
  readonly kind: "text" | "select" | "autocomplete" | "multiselect" | "autocompleteMultiselect";
  readonly message: string;
  readonly options: readonly { readonly value: string; readonly label: string; readonly checked?: boolean }[];
  readonly initial: string | undefined;
  readonly maxItems: number | undefined;
}

/** A prompter that records each question and answers it with `answer`: the values chosen, or null
 *  for a cancel. A single-value question takes the first value. Its guide-rail lines land in `lines`. */
export function recordingPrompter(answer: (asked: Asked) => readonly string[] | null): { readonly ask: Prompter; readonly asked: Asked[]; readonly lines: string[] } {
  const asked: Asked[] = [];
  const lines: string[] = [];
  const record = <Id extends string>(
    kind: Asked["kind"],
    message: string,
    options: readonly { readonly value: Id; readonly label: string; readonly checked?: boolean }[],
    initial: Id | undefined,
    maxItems: number | undefined,
  ): readonly string[] | null => {
    const question: Asked = { kind, message, options: options.map(({ value, label, checked }) => ({ value, label, ...(checked === undefined ? {} : { checked }) })), initial, maxItems };
    asked.push(question);
    return answer(question);
  };
  const ask: Prompter = {
    text(message, suggested) {
      const values = record("text", message, [], suggested, undefined);
      return Promise.resolve(values === null ? null : values[0] ?? null);
    },
    select(message, options, initial) {
      const first = record("select", message, options, initial, undefined)?.[0];
      return Promise.resolve(first === undefined ? null : options.find((option) => option.value === first)?.value ?? null);
    },
    autocomplete(message, options, initial, maxItems) {
      const first = record("autocomplete", message, options, initial, maxItems)?.[0];
      return Promise.resolve(first === undefined ? null : options.find((option) => option.value === first)?.value ?? null);
    },
    multiselect(message, options) {
      const values = record("multiselect", message, options, undefined, undefined);
      return Promise.resolve(values === null ? null : options.filter((option) => values.includes(option.value)).map((option) => option.value));
    },
    autocompleteMultiselect(message, options, maxItems) {
      const values = record("autocompleteMultiselect", message, options, undefined, maxItems);
      return Promise.resolve(values === null ? null : options.filter((option) => values.includes(option.value)).map((option) => option.value));
    },
    step(message) {
      lines.push(message);
    },
    warn(message) {
      lines.push(message);
    },
  };
  return { ask, asked, lines };
}
