// parity: live
import { formatAge, formatHostOffline, formatTimestamp } from "../../src/format.ts";
import { call, printCalls } from "./calls.ts";

const NOW = 1_700_000_000_000;

printCalls([
  call("formatTimestamp", formatTimestamp, 0),
  call("formatTimestamp", formatTimestamp, 0, "minute"),
  call("formatTimestamp", formatTimestamp, 8.64e15 + 1),
  call("formatHostOffline", formatHostOffline, "host", null, NOW),
  call("formatHostOffline", formatHostOffline, "host", 0, NOW),
  call("formatAge", formatAge, NOW - 42_000, NOW),
  call("formatAge", formatAge, NOW - 5 * 60_000, NOW),
  call("formatAge", formatAge, NOW - 3 * 60 * 60_000, NOW),
  call("formatAge", formatAge, 0, NOW),
  call("formatAge", formatAge, "1970-01-01T00:00:00.000Z", NOW),
  call("formatAge", formatAge, "invalid", NOW),
  call("formatAge", formatAge, null, NOW),
  call("formatAge", formatAge, -1, NOW),
]);
