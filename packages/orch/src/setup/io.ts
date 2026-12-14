import { autocomplete, autocompleteMultiselect, select, multiselect, text, spinner, log, isCancel, cancel } from "@clack/prompts";
import type { Terminal } from "../tui/screen.ts";

function isOffered<Id extends string>(value: unknown, options: readonly Id[]): value is Id {
  return typeof value === "string" && options.some((option) => option === value);
}

/** Validate a single prompt answer against the options offered to clack. */
export function validatePromptSelection<Id extends string>(value: unknown, options: readonly Id[]): Id {
  if (isOffered(value, options)) return value;
  throw new Error(`prompt returned a value that was not one of the offered choices: ${String(value)}`);
}

/** Validate every multi-select answer against the options offered to clack. */
export function validatePromptSelections<Id extends string>(value: unknown, options: readonly Id[]): Id[] {
  if (Array.isArray(value) && value.every((entry) => isOffered(entry, options))) {
    return value.filter((entry): entry is Id => isOffered(entry, options));
  }
  throw new Error(`prompt returned a value that was not one of the offered choices: ${String(value)}`);
}

/** Options whose label is the id itself. */
export function idOptions<Id extends string>(ids: readonly Id[]): { value: Id; label: string }[] {
  return ids.map((id) => ({ value: id, label: id }));
}

/** One offered value of a list prompt. */
interface PromptOption<Id extends string> {
  readonly value: Id;
  readonly label: string;
  readonly hint?: string;
  readonly checked?: boolean;
  readonly disabled?: boolean;
}

/** The wizard's questions and its guide-rail lines, on one terminal. Every question answers null
 *  when the person cancels. */
export interface Prompter {
  /** One free-text value, trimmed. `suggested` both hints and answers: enter on an empty field
   *  accepts it, so a step with a known-good value never records the empty string. */
  readonly text: (message: string, suggested?: string) => Promise<string | null>;
  /** One value of `options`, opening on `initial`. */
  readonly select: <Id extends string>(message: string, options: readonly PromptOption<Id>[], initial?: Id) => Promise<Id | null>;
  /** One value of `options` from a searchable view of at most `maxItems` rows. */
  readonly autocomplete: <Id extends string>(message: string, options: readonly PromptOption<Id>[], initial: Id | undefined, maxItems: number) => Promise<Id | null>;
  /** Any number of `options`; each starts checked unless it says `checked: false`. No option
   *  offered answers []. */
  readonly multiselect: <Id extends string>(message: string, options: readonly PromptOption<Id>[]) => Promise<Id[] | null>;
  /** Any number of `options` from a searchable view of at most `maxItems` rows. */
  readonly autocompleteMultiselect: <Id extends string>(message: string, options: readonly PromptOption<Id>[], maxItems: number) => Promise<Id[] | null>;
  /** One progress line inside the guide rail; a raw write to the screen breaks the rail. */
  readonly step: (message: string) => void;
  /** One warning line inside the guide rail. */
  readonly warn: (message: string) => void;
}

const SEARCH_PLACEHOLDER = "Type to search; clear the query to browse all";

// clack's `Option<Value>` is a conditional type, so an unbound `Id` leaves it deferred and nothing
// is assignable to it. Every list prompt below binds Value to `string`, which resolves the
// conditional, and narrows the answer back on the way out: it can only be one of the ids that went in.

/** The prompts of @clack/prompts on `terminal`. With none they run on the process's own keyboard
 *  and screen, which is where clack reads and writes when it is given neither. */
export function prompterOn(terminal?: Terminal): Prompter {
  const on: Partial<Terminal> = terminal ?? {};
  /** Unwrap a clack answer, or write the cancel line and answer null when the person aborts. */
  const answered = <T>(value: T | symbol): T | null => {
    if (!isCancel(value)) return value;
    cancel("Cancelled.", on);
    return null;
  };
  const values = <Id extends string>(options: readonly PromptOption<Id>[]): Id[] => options.map(({ value }) => value);
  const checked = <Id extends string>(options: readonly PromptOption<Id>[]): Id[] => values(options.filter((option) => option.checked !== false));
  return {
    async text(message, suggested) {
      const answer = answered(await text({ ...on, message, ...(suggested !== undefined ? { placeholder: suggested, defaultValue: suggested } : {}) }));
      return answer === null ? null : answer.trim();
    },
    async select(message, options, initial) {
      const answer = answered(await select<string>({
        ...on,
        message,
        options: options.map(({ value, label }) => ({ value, label })),
        ...(initial !== undefined ? { initialValue: initial } : {}),
      }));
      return answer === null ? null : validatePromptSelection(answer, values(options));
    },
    async autocomplete(message, options, initial, maxItems) {
      const answer = answered(await autocomplete<string>({
        ...on,
        message,
        options: options.map(({ value, label, hint }) => ({ value, label, hint })),
        ...(initial !== undefined ? { initialValue: initial } : {}),
        placeholder: SEARCH_PLACEHOLDER,
        maxItems,
      }));
      return answer === null ? null : validatePromptSelection(answer, values(options));
    },
    async multiselect(message, options) {
      if (options.length === 0) return [];
      const answer = answered(await multiselect<string>({
        ...on,
        message,
        options: options.map(({ value, label, hint, disabled }) => ({ value, label, hint: hint ?? "", ...(disabled === undefined ? {} : { disabled }) })),
        required: false,
        initialValues: checked(options),
      }));
      return answer === null ? null : validatePromptSelections(answer, values(options));
    },
    async autocompleteMultiselect(message, options, maxItems) {
      const answer = answered(await autocompleteMultiselect<string>({
        ...on,
        message,
        options: options.map(({ value, label, hint }) => ({ value, label, hint })),
        required: false,
        initialValues: checked(options),
        placeholder: SEARCH_PLACEHOLDER,
        maxItems,
      }));
      return answer === null ? null : validatePromptSelections(answer, values(options));
    },
    step: (message) => log.info(message, on),
    warn: (message) => log.warn(message, on),
  };
}

/** The wizard's prompts on the process's own keyboard and screen. */
export const consolePrompter: Prompter = prompterOn();

/** Wrap a side-effecting call in a clack spinner, marking the stop line failed if it throws. */
export async function withSpinner<T>(startMsg: string, stopMsg: string, fn: () => Promise<T>): Promise<T> {
  const s = spinner();
  s.start(startMsg);
  try {
    const result = await fn();
    s.stop(stopMsg);
    return result;
  } catch (error) {
    s.stop(`${stopMsg} (failed)`);
    throw error;
  }
}
