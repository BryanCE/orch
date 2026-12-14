import type { Readable, Writable } from "node:stream";

/** The keyboard and the screen a prompt runs on. A prompt takes both: `...terminal`. */
export interface Terminal {
  readonly input: Readable;
  readonly output: Writable;
}

/** ASCII escape byte that starts terminal control sequences. */
const ASCII_ESC = 27;
/** ASCII end-of-text byte used for Ctrl-C. */
const ASCII_ETX = 3;
const CSI = `${String.fromCharCode(ASCII_ESC)}[`;
export const ENTER_ALT_SCREEN = `${CSI}?1049h${CSI}?25l`;
export const EXIT_ALT_SCREEN = `${CSI}?1049l${CSI}?25h`;
export const CLEAR_SCREEN = `${CSI}?25l${CSI}H${CSI}2J`;
export const CTRL_C = String.fromCharCode(ASCII_ETX);

/** Apply dim styling with a targeted reset so surrounding terminal styles survive. */
export function dim(text: string): string {
  return `${CSI}2m${text}${CSI}22m`;
}
