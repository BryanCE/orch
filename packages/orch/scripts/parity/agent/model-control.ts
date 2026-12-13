import { printCalls, type ParityCall } from "../calls.ts";
import { resolveRegistryModel } from "../../../src/agent/model-control.ts";
const models = [{ provider: "anthropic", id: "claude-3" }];
async function record(requested: unknown): Promise<ParityCall> {
  try {
    const result = await resolveRegistryModel(requested, (provider, id) => models.find((model) => model.provider === provider && model.id === id), { attempts: 1, delayMs: 0, backoff: 1 });
    return { fn: "ResolveRegistryModel", args: [requested, models], result };
  } catch (error) {
    return { fn: "ResolveRegistryModel", args: [requested, models], result: { error: error instanceof Error ? error.message : String(error) } };
  }
}
const calls = await Promise.all([record("anthropic/claude-3:high"), record("anthropic/missing"), record("invalid"), record(4)]);
printCalls(calls);
