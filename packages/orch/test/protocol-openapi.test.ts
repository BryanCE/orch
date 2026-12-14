import { describe, expect, test } from "bun:test";
import { isRecord } from "../src/json.ts";
import { exportProtocol, snakeCasePropertyProblems } from "../scripts/protocol/export.ts";
import { openApiDocument } from "../scripts/protocol/openapi.ts";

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

  test("snake_case properties are limited to the allowed components", () => {
    expect(snakeCasePropertyProblems({
      components: { schemas: { TunedSettings: { properties: { some_key: {} } } } },
    })).toEqual([]);
    expect(snakeCasePropertyProblems({
      components: { schemas: { Other: { properties: { some_key: {} } } } },
    })).toEqual(["component Other property some_key: wire properties are camelCase"]);
  });

  test("every method's params are a named component, or null for a method that takes none", () => {
    if (!isRecord(doc.components) || !isRecord(doc.components.schemas) || !isRecord(doc["x-orch-methods"])) throw new Error("openapi document has no method schemas");
    const prefix = "#/components/schemas/";
    for (const [method, entry] of Object.entries(doc["x-orch-methods"])) {
      if (!isRecord(entry) || !isRecord(entry.params)) throw new Error(`${method} has no params schema`);
      if (entry.params.type === "null") continue;
      if (typeof entry.params.$ref !== "string" || !entry.params.$ref.startsWith(prefix)) throw new Error(`${method} params are not a reference`);
      expect(doc.components.schemas[entry.params.$ref.slice(prefix.length)]).toBeDefined();
    }
  });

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

  test("reuses an existing component for a matching method body", () => {
    const fixture = openApiDocument({
      methods: {
        fixture: {
          properties: {
            params: { type: "object", properties: { id: { type: "string" }, value: { type: "string", description: "A value." } }, required: ["id", "value"] },
            result: { type: "null" },
          },
        },
      },
      streams: {},
      defs: { Existing: { type: "object", properties: { value: { type: "string", description: "Another description." } }, required: ["value"] } },
      routes: { fixture: { verb: "post", path: "/fixture/{id}", tag: "setup", summary: "Fixture.", description: "Exercise body reuse." } },
      version: "test",
      tcpPort: 1,
      extensions: {},
    });
    if (!isRecord(fixture) || !isRecord(fixture.paths) || !isRecord(fixture.components) || !isRecord(fixture.components.schemas)) throw new Error("fixture document is malformed");
    const path = fixture.paths["/fixture/{id}"];
    if (!isRecord(path) || !isRecord(path.post)) throw new Error("fixture operation is missing");
    const operation = path.post;
    if (!isRecord(operation.requestBody) || !isRecord(operation.requestBody.content) || !isRecord(operation.requestBody.content["application/json"])) throw new Error("fixture body is missing");
    expect(operation.requestBody.content["application/json"].schema).toEqual({ $ref: "#/components/schemas/Existing" });
    expect(Object.hasOwn(fixture.components.schemas, "FixtureBody")).toBe(false);
  });

  test("adds discriminators only to tagged unions", () => {
    const fixture = openApiDocument({
      methods: {},
      streams: {},
      defs: {
        Tagged: { oneOf: [{ $ref: "#/$defs/First" }, { $ref: "#/$defs/Second" }] },
        First: { type: "object", required: ["kind"], properties: { kind: { const: "first" } } },
        Second: { type: "object", required: ["kind"], properties: { kind: { enum: ["second"] } } },
        Untagged: { oneOf: [{ type: "string" }, { type: "number" }] },
      },
      routes: {},
      version: "test",
      tcpPort: 1,
      extensions: {},
    });
    if (!isRecord(fixture) || !isRecord(fixture.components) || !isRecord(fixture.components.schemas)) throw new Error("fixture has no component schemas");
    const tagged = fixture.components.schemas.Tagged;
    const untagged = fixture.components.schemas.Untagged;
    if (!isRecord(tagged) || !isRecord(untagged)) throw new Error("fixture unions are missing");
    expect(tagged.discriminator).toEqual({ propertyName: "kind", mapping: { first: "#/components/schemas/First", second: "#/components/schemas/Second" } });
    expect(Object.hasOwn(untagged, "discriminator")).toBe(false);
  });
});
