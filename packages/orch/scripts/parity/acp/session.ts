import { callAsync, printCalls } from "../calls.ts";
import { openAcpSession } from "../../../src/acp/session.ts";
import { defaultFakeScript, fakeAcpAgent, turn } from "../../../test/helpers/fake-acp-agent.ts";

async function sessionTurn() {
  const fake = fakeAcpAgent(defaultFakeScript({ turns: [turn()] }));
  const session = await openAcpSession(
    fake.streams,
    { kind: "new", cwd: "/work/project" },
    { onUpdate: () => undefined, onPermission: () => Promise.resolve(null) },
    { name: "orch-test", version: "test" },
  );
  const sessionId = session.sessionId;
  const stop = await session.prompt("hello");
  await session.close();
  return { sessionId, stop, methods: fake.received.map((request) => request.method) };
}

printCalls([await callAsync("sessionTurn", sessionTurn)]);
