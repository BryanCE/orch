import { describe, expect, test } from "bun:test";
import { isRecord } from "../src/json.ts";
import { exportProtocol } from "../scripts/protocol/export.ts";

const RESPONSE_NAMES = ["BadRequest", "Forbidden", "NotFound", "Conflict", "InternalServerError", "ServiceUnavailable"];
const RESPONSE_REF = "#/components/responses/";

interface Operation {
  readonly operationId: string;
  readonly summary: string;
  readonly description: string;
  readonly responses: Record<string, unknown>;
}

function document(): Record<string, unknown> {
  const result = exportProtocol();
  if (!("text" in result)) throw new Error(`protocol export failed: ${result.problems.join("; ")}`);
  const parsed: unknown = JSON.parse(result.text);
  if (!isRecord(parsed)) throw new Error("openapi document is not an object");
  return parsed;
}

function operations(doc: Record<string, unknown>): Operation[] {
  if (!isRecord(doc.paths)) throw new Error("openapi document has no paths");
  const found: Operation[] = [];
  for (const item of Object.values(doc.paths)) {
    if (!isRecord(item)) throw new Error("openapi path item is not an object");
    for (const op of Object.values(item)) {
      if (!isRecord(op) || typeof op.operationId !== "string" || typeof op.summary !== "string" || typeof op.description !== "string" || !isRecord(op.responses)) throw new Error("openapi operation is malformed");
      found.push({ operationId: op.operationId, summary: op.summary, description: op.description, responses: op.responses });
    }
  }
  return found;
}

describe("protocol openapi export", () => {
  const doc = document();

  test("components.responses holds each error response once", () => {
    if (!isRecord(doc.components) || !isRecord(doc.components.responses)) throw new Error("openapi document has no components.responses");
    expect(Object.keys(doc.components.responses).sort()).toEqual([...RESPONSE_NAMES].sort());
  });

  test("every non-200 response of every operation is a reference to a component response", () => {
    for (const op of operations(doc)) {
      for (const [status, response] of Object.entries(op.responses)) {
        if (status === "200") continue;
        expect(isRecord(response) && typeof response.$ref === "string" && response.$ref.startsWith(RESPONSE_REF)).toBe(true);
      }
    }
  });

  test("every operation has a description that is not its summary and ends with a full stop", () => {
    for (const op of operations(doc)) {
      expect(op.description.trim().length).toBeGreaterThan(0);
      expect(op.description).not.toBe(op.summary);
      expect(op.description.endsWith(".")).toBe(true);
    }
  });

  test("only subscribe-events answers 409", () => {
    const answering = operations(doc).filter((op) => Object.hasOwn(op.responses, "409")).map((op) => op.operationId);
    expect(answering).toEqual(["subscribe-events"]);
  });
});
