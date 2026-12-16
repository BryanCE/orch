import type { GlobalSettings, NotificationPosition } from "../../types/settings.ts";
import type { HerdrCli } from "./cli.ts";
import { notificationText } from "../../notify/format.ts";
import { readNotificationAnswer } from "./wire.ts";
import type { NotificationIo, Notifier } from "../../types/notify.ts";
import { retryingAsync } from "../../retry.ts";
import type { RetryPolicy } from "../../types/core.ts";

/** True when herdr is one of the plexers orch launches agents into. */
function herdrRunsAgents(settings: GlobalSettings | null): boolean {
  return settings?.enabled.backends.includes("herdr") ?? false;
}

/** Herdr-owned native notification sink. */
export function createHerdrNotifier(cli: HerdrCli): Notifier {
  const io: NotificationIo = { send: (args) => cli.answer([...args]) };
  return {
    id: "herdr",
    label: "Herdr",
    metadata: { description: "Herdr native notifications", requiredConfig: [] },
    remediation: "fix: enable the herdr plexer in orch setup, and start herdr so its control socket answers",
    available: async (settings) => herdrRunsAgents(settings) && await cli.reachable(),
    // Installed and enabled, with no server answering: a host reached over ssh, or one where
    // herdr is simply closed. Nothing is wrong with the setup.
    dormant: async (settings) => herdrRunsAgents(settings) && await cli.version() !== null && !(await cli.reachable())
      ? "herdr is installed and enabled, and is not running now; its notifications resume when it starts"
      : null,
    deliver: (event, _config, settings) => {
      const { position, title_chars: titleChars } = settings.notification;
      return deliverHerdrNotification(notificationText(event, { summaryChars: titleChars }), position, io);
    },
  };
}

/**
 * How many times a `busy` herdr is waited out before the notification is given up.
 * Bounded on purpose: the daemon delivers notifications, and a caller that waits
 * forever for a screen stops doing the work it was actually running.
 */
const BUSY_RETRIES = 4;

/** One toast's display window. herdr shows one at a time, so the next send has to
 *  land after the current one clears — that is what gives each notification the
 *  same full window herdr's own native ones get. */
const BUSY_WAIT_MS = 2500;

/** herdr answers a refused notification with a reason. Only `busy` is transient:
 *  it means another toast holds the screen right now, which waiting fixes.
 *  `disabled`, `rate_limited` and `no_foreground_client` are facts about the
 *  session, and retrying them just burns the daemon's time. */
const TRANSIENT_REASON = "busy";

/** The tries a busy herdr gets, one toast window apart, through the one retry module. A send that
 *  throws is not retried: herdr could not be run at all, which waiting does not fix. */
const BUSY_POLICY: RetryPolicy = { attempts: BUSY_RETRIES + 1, delayMs: BUSY_WAIT_MS, backoff: 1, retryable: () => false };

/** Herdr's answer to `notification show`. Verified, never asserted: this is a line
 *  of text off another process's stdout, so it is `unknown` until it is checked. */
export function isNotificationShown(output: string): boolean {
  return readNotificationAnswer(output)?.shown === true;
}

/**
 * Deliver one toast, waiting out a busy screen instead of dropping it.
 *
 * The bug this exists to fix: herdr shows ONE toast at a time and answers every
 * other send with `{"shown":false,"reason":"busy"}` while exiting 0. orch read the
 * exit code only, so a wave of eight agents produced one visible notification and
 * seven silent losses that were all reported as delivered.
 */
export async function deliverHerdrNotification(text: { title: string; body: string }, position: NotificationPosition, io: NotificationIo): Promise<boolean> {
  const args = ["notification", "show", text.title, "--body", text.body, "--position", position];
  const answer = await retryingAsync("herdr notification", async () => readNotificationAnswer(await io.send(args)), BUSY_POLICY, {
    ...(io.wait === undefined ? {} : { sleepAsync: io.wait }),
    // An answer that could not be read, or a busy screen, is worth the next try. Any other refusal
    // is a final answer, not a slot to retry into.
    retryOnResult: (read) => read === null || (read.shown !== true && read.reason === TRANSIENT_REASON),
  });
  return answer?.shown === true;
}
