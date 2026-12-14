import { callAsync, printCalls } from "../calls.ts";
import { openSessionOn, type SessionLaunch } from "../../../src/adapters/opencode-session.ts";
import type { OpencodeServer } from "../../../src/adapters/opencode-server.ts";
import type { SessionOpen, SessionOpenContext } from "../../../src/types/held-session.ts";
import { fakePipes } from "../../../test/helpers/fake-pipes.ts";
import { recordingLogger } from "../../../test/helpers/logger.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";

function server(responses: unknown[]) {
  const calls: { method: string; path: string; body: unknown }[] = [];
  const instance: OpencodeServer = {
    url: "http://fake",
    pid: 1,
    clientEnv: {},
    exited: Promise.resolve(),
    onStderr: () => undefined,
    call: (method, path, body) => {
      calls.push({ method, path, body });
      const response = responses.shift();
      return response instanceof Error ? Promise.reject(response) : Promise.resolve(response);
    },
    listen: () => () => undefined,
  };
  return { instance, calls };
}

const context: SessionOpenContext = {
  // The shortest wait the settings allow: a missing model is refused after one more read at most.
  settings: () => settingsFixtureValue({ timeouts: { server_ready_ms: 1, spawn_attach_poll_ms: 1 } }),
  logger: recordingLogger().logger,
  pipes: fakePipes().provider,
};

/** The calls with a repeat of the call before it left out: how often the wait for a model reads the
 *  catalogue again depends on the clock. */
function withoutRepeats<T>(calls: readonly T[]): T[] {
  return calls.filter((made, index) => index === 0 || JSON.stringify(made) !== JSON.stringify(calls[index - 1]));
}

async function run(open: SessionOpen, launch: SessionLaunch, responses: unknown[]) {
  const fake = server(responses);
  try {
    const sessionId = await openSessionOn(fake.instance, open, launch, context);
    return { sessionId, calls: withoutRepeats(fake.calls) };
  } catch (error) {
    return { error: error instanceof Error ? error.message : String(error), calls: withoutRepeats(fake.calls) };
  }
}

const modelResponse = { data: [{ providerID: "vendor", id: "model", variants: [{ id: "high" }] }] };
const calls = [
  await callAsync("OpenSessionOn", (open: SessionOpen, launch: SessionLaunch) => run(open, launch, [modelResponse, { data: { id: "session 1" } }, null]), { kind: "new", cwd: "/work" }, { model: "vendor/model", thinking: "high", env: { TOKEN: "secret" } }),
  await callAsync("OpenSessionOn", (open: SessionOpen, launch: SessionLaunch) => run(open, launch, [{ data: { id: "existing" } }, null]), { kind: "existing", cwd: "/work", sessionId: "existing" }, { model: undefined, thinking: undefined, env: {} }),
  await callAsync("OpenSessionOn", (open: SessionOpen, launch: SessionLaunch) => run(open, launch, [{ data: [] }]), { kind: "new", cwd: "/work" }, { model: "vendor/missing", thinking: undefined, env: {} }),
];
printCalls(calls);
