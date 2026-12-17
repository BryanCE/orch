import { recordingLogger } from "./helpers/logger.ts";
import { afterEach, describe, expect, test } from "bun:test";

import { startEventsTransport, parseEventsOptions } from "../src/commands/events.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { PendingQuestionView } from "../src/protocol/shapes/fleet.ts";
import type { EventsContext } from "../src/commands/events.ts";
import { testServices } from "./helpers/services.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";
const roots: OrchDir[] = [];

afterEach(() => {
  while (roots.length > 0) removeTempDir(roots.pop() ?? "");
});

describe("events pending-question snapshot", () => {
  test("close waits for the snapshot RPC and prevents its late emissions", async () => {
    const root = tempOrchDir("orch-events-close-");
    roots.push(root);
    const previous = process.env.ORCH_DIR;
    process.env.ORCH_DIR = root;
    const snapshot = Promise.withResolvers<{ questions: PendingQuestionView[] }>();
    const server = await startRpcServer(TEST_HERE, root, stubRpcHandlers({ questions: () => snapshot.promise }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
    const received: NotifyEvent[] = [];
    const context: EventsContext = { options: parseEventsOptions([]), accepts: () => true, emit: (event) => { received.push(event); return true; } };
    const transport = startEventsTransport(context, testServices({ orchDir: root, settings: null }), "events");
    try {
      const closing = transport.close();
      let finished = false;
      void transport.done.then(() => { finished = true; });
      await new Promise((resolve) => setTimeout(resolve, 20));
      expect(finished).toBe(false);
      snapshot.resolve({ questions: [] });
      await closing;
      await transport.done;
      expect(received).toEqual([]);
    } finally {
      snapshot.resolve({ questions: [] });
      await server.close();
      if (previous === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previous;
    }
  });
  test("a late watcher receives every open question through the event writer", async () => {
    const root = tempOrchDir("orch-events-open-");
    roots.push(root);
    const previous = process.env.ORCH_DIR;
    process.env.ORCH_DIR = root;
    const question: PendingQuestionView = { host: TEST_HOST, space: null,
      questionId: "q1",
      options: [],
      agentId: "agent1",
      key: "agent1",
      name: "worker",
      question: "Approve the change?",
      askedAt: 100,
    };
    const server = await startRpcServer(TEST_HERE, root, stubRpcHandlers({ questions: () => ({ questions: [question] }) }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
    const received: { event: NotifyEvent; seq: number }[] = [];
    const { promise: firstEvent, resolve: arrived } = Promise.withResolvers<void>();
    const context: EventsContext = {
      options: parseEventsOptions([]),
      accepts: () => true,
      emit: (event, seq) => {
        received.push({ event, seq });
        arrived();
        return true;
      },
    };
    const transport = startEventsTransport(context, testServices({ orchDir: root, settings: null }), "events");
    try {
      // The snapshot crosses the socket; wait on the event, not on a clock.
      await Promise.race([firstEvent, new Promise<void>((_resolve, reject) => setTimeout(() => reject(new Error("no snapshot within 2s")), 2000))]);
      await new Promise((resolve) => setTimeout(resolve, 20));
      expect(received).toHaveLength(1);
      const first = received[0];
      expect(first?.event.type).toBe("asking");
      if (first?.event.type !== "asking") throw new Error("expected asking event");
      expect(first.event.key).toBe("agent1");
      expect(first.event.oldState).toBe("asking");
      expect(first.event.newState).toBe("asking");
      expect(first.event.askCount).toBe(1);
      expect(first?.seq).toBe(0);
    } finally {
      await transport.close();
      await server.close();
      if (previous === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previous;
    }
  });
});
