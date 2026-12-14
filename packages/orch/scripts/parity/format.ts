// parity: live
import { formatAge, formatHostOffline, formatTimestamp } from "../../src/format.ts";
import { call, printCalls } from "./calls.ts";

printCalls([
  call("formatTimestamp", formatTimestamp, 0),
  call("formatTimestamp", formatTimestamp, 0, "minute"),
  call("formatTimestamp", formatTimestamp, 8.64e15 + 1),
  call("formatHostOffline", formatHostOffline, "host", null),
  call("formatHostOffline", formatHostOffline, "host", 0),
  call("formatAge", formatAge, Date.now() - 42_000),
  call("formatAge", formatAge, Date.now() - 5 * 60_000),
  call("formatAge", formatAge, Date.now() - 3 * 60 * 60_000),
  call("formatAge", formatAge, 0),
  call("formatAge", formatAge, "1970-01-01T00:00:00.000Z"),
  call("formatAge", formatAge, "invalid"),
  call("formatAge", formatAge, null),
  call("formatAge", formatAge, -1),
]);
