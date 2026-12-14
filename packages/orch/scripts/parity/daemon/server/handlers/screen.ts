#!/usr/bin/env bun
/** Records attachHeld against the terminal and screen fakes. */
import { attachHeld } from "../../../../../src/daemon/server/handlers/screen.ts";
import { FakeScreenHolder } from "../../../../../test/helpers/screen-holder.ts";
import type { ScreenChunk } from "../../../../../src/protocol/screen.ts";
import type { ScreenConnection, ScreenSource } from "../../../../../src/types/screen.ts";
import type { HeldTerminal } from "../../../../../src/types/pty.ts";
import { callAsync, printCalls } from "../../../calls.ts";

async function attachHeldCase(): Promise<unknown> {
  const holder = new FakeScreenHolder();
  const terminal: HeldTerminal = { kind: "login", id: "screen-parity" };
  holder.hold(terminal.id, "first");
  const chunks: { key: string; chunk: ScreenChunk }[] = [];
  let source: ScreenSource | undefined;
  let opened: { key: string; queueBytes: number } | undefined;
  const screens: ScreenConnection = {
    open: (key, openedSource, queueBytes) => { opened = { key, queueBytes }; source = openedSource; },
    push: (key, chunk) => { chunks.push({ key, chunk }); },
    source: () => { throw new Error("not used"); },
    attached: () => false,
    close: () => undefined,
    closeAll: () => undefined,
  };
  attachHeld(holder, screens, terminal, { cols: 80, rows: 24 }, 4096);
  holder.print(terminal.id, "second");
  await source?.input("keys");
  await source?.resize(90, 30);
  source?.refresh();
  const sizes = holder.sizes(terminal.id);
  const input = holder.input(terminal.id);
  const snapshots = holder.snapshots.get(terminal.id);
  holder.exit(terminal.id, { exitCode: 3, signal: null });
  source?.release();
  return { opened, sizes, input, snapshots, chunks };
}

printCalls([await callAsync("attachHeld", attachHeldCase)]);
