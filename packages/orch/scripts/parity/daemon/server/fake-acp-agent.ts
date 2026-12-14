import { createInterface } from "node:readline";

const input = createInterface({ input: process.stdin });
for await (const line of input) {
  const parsed: unknown = JSON.parse(line);
  if (typeof parsed !== "object" || parsed === null || !("method" in parsed) || parsed.method !== "initialize" || !("id" in parsed) || (typeof parsed.id !== "number" && typeof parsed.id !== "string")) continue;
  const requestId = parsed.id;
  if (requestId !== undefined) {
    process.stdout.write(`${JSON.stringify({ jsonrpc: "2.0", id: requestId, result: { protocolVersion: 1, agentCapabilities: { loadSession: true, sessionCapabilities: { resume: {} } }, agentInfo: { name: "parity-agent", version: "1.0" } } })}\n`);
  }
}
