import { deliverHerdrNotification, isNotificationShown } from "../../../../src/backends/herdr/notify.ts";
import { call, printCalls } from "../../calls.ts";
import type { NotificationIo } from "../../../../src/types/notify.ts";

const shown = '{"shown":true}';
const busy = '{"shown":false,"reason":"busy"}';
const refused = '{"shown":false,"reason":"disabled"}';
const cases = [
  call("isNotificationShown", isNotificationShown, shown),
  call("isNotificationShown", isNotificationShown, busy),
  call("isNotificationShown", isNotificationShown, "not json"),
  call("deliverHerdrNotification", deliverHerdrNotification, { title: "π", body: "body" }, "top-right", { send: () => shown, wait: (ms) => { void ms; } } satisfies NotificationIo),
  call("deliverHerdrNotification", deliverHerdrNotification, { title: "title", body: "body" }, "top-left", { send: () => refused, wait: (ms) => { void ms; } } satisfies NotificationIo),
  call("deliverHerdrNotification", deliverHerdrNotification, { title: "title", body: "body" }, "bottom-left", { send: () => busy, wait: (ms) => { void ms; } } satisfies NotificationIo),
];
printCalls(cases);
