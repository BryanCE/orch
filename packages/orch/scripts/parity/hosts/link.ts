import { PassThrough } from "node:stream";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { HostLinks, type LinkSpawner } from "../../../src/hosts/link.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { testServices } from "../../../test/helpers/services.ts";

const settings = settingsFixtureValue({ hosts: { box: { dest: "box" } } });

const calls: ParityCall[] = [];
for (const reply of [
  '{"kind":"error","id":0,"error":{"code":"HANDLER_ERROR","message":"denied"}}\n',
  '{"kind":"reply","id":0,"result":{"host":{"id":"","name":"box","os":"linux"},"version":"1","commit":null}}\n',
]) {
  const written: string[] = [];
  const spawn: LinkSpawner = () => {
    const stdin = new PassThrough();
    stdin.setEncoding("utf8");
    stdin.on("data", (chunk: string) => written.push(chunk));
    const stdout = new PassThrough();
    const stderr = new PassThrough();
    queueMicrotask(() => stdout.end(reply));
    return { stdin, stdout, stderr, exited: new Promise(() => undefined), kill: () => undefined };
  };
  const orchDir = orchDirAt("/work/orch");
  const services = testServices({ orchDir });
  const hosts = new HostLinks({
    orchDir,
    settings: () => settings,
    logger: services.logger,
    events: () => undefined,
    agents: () => undefined,
    changed: () => undefined,
    spawn,
  });
  calls.push(await callAsync("HostLinks.link.connect", async () => {
    try {
      await hosts.link("box").connect();
      return { written };
    } catch (error: unknown) {
      return { written, error: error instanceof Error ? error.message : String(error) };
    } finally {
      hosts.closeAll();
    }
  }));
}
printCalls(calls);
