import { call, printCalls } from "../calls.ts";
import { MAIL_DELIVERIES, NOTIFICATION_POSITIONS, UPDATE_CHANNELS } from "../../../src/types/settings.ts";

const calls = [
  call("MAIL_DELIVERIES", () => MAIL_DELIVERIES),
  call("UPDATE_CHANNELS", () => UPDATE_CHANNELS),
  call("NOTIFICATION_POSITIONS", () => NOTIFICATION_POSITIONS),
];

printCalls(calls);
