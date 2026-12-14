#!/usr/bin/env bun
import { PtyHold } from "../../../../src/daemon/server/held.ts";
import type { PtyProvider } from "../../../../src/types/pty.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

seededState();
const provider: PtyProvider = { spawn: async () => { throw new Error("unexpected PTY spawn"); } };
const holder = new PtyHold(provider, () => ({ cols: 80, rows: 24, scrollback_lines: 100, term: "xterm-256color" }));

printCalls([
  call("count", () => holder.count()),
  call("openScreenCount", (key: string) => { holder.openScreen(key, { cols: 80, rows: 24 }); return holder.count(); }, "screen-a"),
  call("duplicateScreen", (key: string) => holder.openScreen(key, { cols: 80, rows: 24 }), "screen-a"),
]);
