/** Drives a settings editor with a script of keys: a session over one in-memory settings file, on a
 *  terminal that types the script, and what the run left behind.
 *
 *  A key is a name from KEY_BYTES or one character. The keyboard types the next key only once a
 *  prompt is reading and has taken the key before it, so a script reads as a person's keys in
 *  order. A script must leave every prompt it opens: with no key left, a prompt waits for ever. */
import { PassThrough, Writable } from "node:stream";
import { inMemorySettingsManager } from "../../../../src/settings/manager.ts";
import { projectSettingsPath } from "../../../../src/settings/schema.ts";
import { errorMessage } from "../../../../src/util.ts";
import { openSession, type Session, type SettingsLayers } from "../../../../src/settings/shell/state.ts";
import type { Terminal } from "../../../../src/tui/screen.ts";

/** The bytes a terminal sends for each named key. */
const KEY_BYTES: Readonly<Record<string, string>> = {
  up: "\x1b[A",
  down: "\x1b[B",
  right: "\x1b[C",
  left: "\x1b[D",
  return: "\r",
  escape: "\x1b",
  space: " ",
  backspace: "\x7f",
  tab: "\t",
  "ctrl+c": "\x03",
  "ctrl+d": "\x04",
  "ctrl+u": "\x15",
};

/** The size every scripted screen has, on both sides. */
const SCREEN_SIZE = { columns: 100, rows: 30 };

export const SETTINGS_FILE = projectSettingsPath("/orch/settings.json");

function bytesOf(key: string): string {
  const named = KEY_BYTES[key];
  if (named !== undefined) return named;
  if ([...key].length !== 1) throw new Error(`${JSON.stringify(key)} is neither a key name nor one character`);
  return key;
}

interface ScriptedTerminal extends Terminal {
  /** How many keys of the script no prompt took. */
  readonly keysLeft: () => number;
}

/** A terminal that types `keys` and draws on a screen of SCREEN_SIZE nobody reads. */
export function scriptedTerminal(keys: readonly string[]): ScriptedTerminal {
  const input = new PassThrough();
  const pending = keys.map(bytesOf);
  let typed = false;
  /** Type the next key, when a reader is on the keyboard and the last key has been taken. A reader
   *  is a second listener: this keyboard's own keypress listener and the decoder's data listener
   *  are the first of each. */
  const typeNext = (): void => {
    if (typed || (input.listenerCount("keypress") < 2 && input.listenerCount("data") < 2)) return;
    const key = pending.shift();
    if (key === undefined) return;
    typed = true;
    input.write(key);
  };
  input.on("keypress", () => {
    typed = false;
    setImmediate(typeNext);
  });
  input.on("newListener", (event) => {
    if (event === "keypress" || event === "data") setImmediate(typeNext);
  });
  const output = Object.assign(new Writable({ write: (_chunk, _encoding, done) => { done(); } }), SCREEN_SIZE);
  return { input, output, keysLeft: () => pending.length };
}

/** Layers over one in-memory global settings file, each write made at once. */
export function layersOver(text: string, more: Partial<Pick<SettingsLayers, "signer" | "prompts">> = {}): SettingsLayers {
  return {
    global: inMemorySettingsManager(text, SETTINGS_FILE),
    project: null,
    signer: null,
    save: (write) => {
      write();
      return Promise.resolve();
    },
    prompts: () => Promise.resolve({ host: null, file: { kind: "default", path: SETTINGS_FILE }, entries: [] }),
    ...more,
  };
}

/** What a driven run left behind. */
export interface Driven {
  readonly returned: unknown;
  readonly error: string | null;
  readonly settings: unknown;
  readonly focused: string | null;
  readonly filter: string;
  readonly searching: boolean;
  readonly status: string | null;
  readonly quit: boolean;
  readonly keysLeft: number;
}

/** Run one editor function on a session over `layers`, focused on the row `focus` names, with `keys`
 *  typed at it. */
export async function driven(layers: SettingsLayers, focus: string | null, keys: readonly string[], run: (session: Session) => Promise<unknown>): Promise<Driven> {
  const terminal = scriptedTerminal(keys);
  const session = openSession(layers, { kind: "global" }, terminal);
  if (focus !== null) {
    const index = session.state.settings.findIndex((entry) => entry.spec.key === focus);
    if (index < 0) throw new Error(`no setting ${focus}`);
    session.state = { ...session.state, focusedIndex: index };
  }
  let returned: unknown = null;
  let error: string | null = null;
  try {
    returned = await run(session) ?? null;
  } catch (thrown: unknown) {
    error = errorMessage(thrown);
  }
  return {
    returned,
    error,
    settings: layers.global.current(),
    focused: session.state.settings[session.state.focusedIndex]?.spec.key ?? null,
    filter: session.filter,
    searching: session.searching,
    status: session.status ?? null,
    quit: session.quit,
    keysLeft: terminal.keysLeft(),
  };
}
