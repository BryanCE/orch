import { call, printCalls } from "../../calls.ts";
import { outcomeOf } from "../../../src/acp/entries.ts";
import type { StopReason } from "@agentclientprotocol/sdk";

const stops: StopReason[] = ["end_turn", "cancelled", "refusal", "max_tokens", "max_turn_requests"];
printCalls(stops.map((stop) => call("outcomeOf", outcomeOf, stop)));
