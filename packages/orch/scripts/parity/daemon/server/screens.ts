import { Writable } from "node:stream";
import { call, printCalls } from "../../calls.ts";
import { screenConnection } from "../../../../src/daemon/server/screens.ts";
import type { ScreenSource } from "../../../../src/types/screen.ts";

class Output extends Writable {
  readonly lines: string[] = [];
  blockNext = false;

  override _write(chunk: Buffer, _encoding: BufferEncoding, done: (error?: Error | null) => void): void {
    this.lines.push(chunk.toString());
    done();
  }

  override write(chunk: string | Uint8Array): boolean {
    const accepted = !this.blockNext;
    this.blockNext = false;
    super.write(chunk);
    return accepted;
  }
}

function exercise(): unknown {
  const out = new Output();
  const connection = screenConnection(out);
  const stats = { refresh: 0, release: 0 };
  const source: ScreenSource = {
    input: () => undefined,
    resize: () => undefined,
    refresh: () => { stats.refresh += 1; },
    release: () => { stats.release += 1; },
  };
  connection.open("a", source, 1);
  out.blockNext = true;
  connection.push("a", { kind: "data", data: "first" });
  connection.push("a", { kind: "data", data: "queued" });
  out.emit("drain");
  connection.push("a", { kind: "snapshot", data: "fresh" });
  connection.push("a", { kind: "end", reason: "closed" });
  connection.closeAll();
  return { lines: out.lines.map((line) => line.trimEnd()), stats, attached: connection.attached("a") };
}

printCalls([call("ScreenConnection", exercise)]);
