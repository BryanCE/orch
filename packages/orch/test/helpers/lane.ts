import { LANE, type Lane } from "../../src/protocol/lane.ts";

/** A lane for a fixture, parsed as the CLI parses one. */
export function lane(name: string): Lane {
  return LANE.parse(name);
}
