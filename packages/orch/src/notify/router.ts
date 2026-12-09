import type { Logger, OrchDir } from "../types/core.ts";
import { NOTIFY_DEFAULT_ON, NOTIFY_IDS } from "../settings/schema.ts";
import { commandArgv, commandAvailable, createBuiltinNotifiers, stringArray } from "./sinks.ts";
import { oneLine } from "./format.ts";
import type { AgentState } from "../shared/harness.ts";
import type { NotifyEvent } from "../protocol/notify.ts";
import type { Notifier } from "../types/notify.ts";
import type { NotifyEntry } from "../types/settings.ts";
import type { InstallSettings } from "../types/settings.ts";
import { eventState } from "./event.ts";

function warning(logger: Logger, message: string): void { logger.warn("notify.failed", { message }); }

/** The sink ids are the discriminants settings.ts's `NotifyEntrySchema` already
 *  declares. Re-listing them here made a second copy that could drift, and put a
 *  plexer name in core where Rule 10 forbids it. */
function isNotifyId(value: string): value is NotifyEntry["id"] {
  return NOTIFY_IDS.includes(value);
}

function statesFor(entry: NotifyEntry): readonly AgentState[] { return entry.on ?? NOTIFY_DEFAULT_ON; }
function configFor(entry: NotifyEntry): Record<string, unknown> {
  if (entry.id === "webhook") return { url: entry.url };
  if (entry.id === "command") return { command: commandArgv(entry.command) };
  return {};
}

function findConfigErrors(entry: NotifyEntry, notifier: Notifier, config: Record<string, unknown>): string[] {
  return notifier.metadata.requiredConfig.flatMap((field) => {
    const name = field.name;
    const value = config[name];
    return name === "command" ? (stringArray(value)?.length ? [] : [`${entry.id} requires ${name}`]) : (typeof value === "string" && value.trim() ? [] : [`${entry.id} requires ${name}`]);
  });
}

class NotifierRegistry {
  private readonly notifiers: Map<NotifyEntry["id"], Notifier>;
  private readonly emitWarning: (message: string) => void;

  /** The settings every availability probe is judged against. What a sink reads
   *  from them is the sink's business; the router only carries them through the port. */
  private readonly settings: InstallSettings | null;

  constructor(orchDir: OrchDir, settings: InstallSettings | null, notifiers: readonly Notifier[] = createBuiltinNotifiers(), options: { warn?: (message: string) => void; logger?: Logger } = {}) {
    this.settings = settings;
    const logger = options.logger;
    this.emitWarning = options.warn ?? (logger === undefined ? () => undefined : (message) => warning(logger, message));
    this.notifiers = new Map(notifiers.flatMap((notifier) => isNotifyId(notifier.id) ? [[notifier.id, notifier]] : []));
  }

  async deliver(entry: NotifyEntry, event: NotifyEvent): Promise<boolean> {
    const state = eventState(event);
    if (state === undefined || !statesFor(entry).includes(state)) return true;
    const notifier = this.notifiers.get(entry.id);
    if (!notifier) { this.emitWarning(`${entry.id} notifier is not registered`); return false; }
    const config = configFor(entry);
    const errors = findConfigErrors(entry, notifier, config);
    if (errors.length) { this.emitWarning(errors.join("; ")); return false; }
    // Send throws real errors. A delivery failure reaches the caller unchanged;
    // it is never converted to `false`.
    if (entry.id === "command" && !commandAvailable(config)) return false;
    if (!(await notifier.available(this.settings))) return false;
    return await notifier.deliver(event, config, this.settings);
  }

  validate(entry: NotifyEntry): string[] {
    const notifier = this.notifiers.get(entry.id);
    if (!notifier) return [`unknown notifier: ${entry.id}`];
    const config = configFor(entry);
    return findConfigErrors(entry, notifier, config);
  }

  notifierFor(entry: NotifyEntry): Notifier | undefined { return this.notifiers.get(entry.id); }

  /** Whether a configured notifier can deliver now. `dormant` says it is set up and what it
   *  delivers through is not running, which is no fault of the configuration. */
  async reachable(entry: NotifyEntry): Promise<{ available: boolean; reason?: string; error?: string; dormant?: string }> {
    const errors = this.validate(entry);
    if (errors.length) return { available: false, reason: errors.join("; ") };
    const notifier = this.notifiers.get(entry.id);
    if (!notifier) return { available: false, reason: "unknown notifier" };
    const config = configFor(entry);
    try {
      if (entry.id === "command" && !commandAvailable(config)) return { available: false, reason: "configured command is not on PATH" };
      if (await notifier.available(this.settings)) return { available: true };
      const dormant = notifier.dormant?.(this.settings) ?? null;
      return dormant === null ? { available: false, reason: "host integration unavailable" } : { available: false, dormant };
    } catch (error: unknown) { return { available: false, error: oneLine(error) }; }
  }

  async deliverAll(entries: readonly NotifyEntry[], event: NotifyEvent): Promise<boolean[]> {
    return Promise.all(entries.map((entry) => this.deliver(entry, event)));
  }

  notify(entries: readonly NotifyEntry[], event: NotifyEvent): void {
    for (const entry of entries) {
      const state = eventState(event);
      if (state === undefined || !statesFor(entry).includes(state)) continue;
      queueMicrotask(() => { void this.deliver(entry, event); });
    }
  }
}

export function createNotifierRegistry(orchDir: OrchDir, settings: InstallSettings | null, notifiers: readonly Notifier[] = createBuiltinNotifiers(), options: { warn?: (message: string) => void; logger?: Logger } = {}): NotifierRegistry {
  return new NotifierRegistry(orchDir, settings, notifiers, options);
}

export async function deliver(orchDir: OrchDir, settings: InstallSettings | null, entry: NotifyEntry, event: NotifyEvent, logger?: Logger): Promise<boolean> {
  return createNotifierRegistry(orchDir, settings, undefined, { logger }).deliver(entry, event);
}

export function notify(orchDir: OrchDir, settings: InstallSettings | null, entries: readonly NotifyEntry[], event: NotifyEvent, logger?: Logger): void {
  createNotifierRegistry(orchDir, settings, undefined, { logger }).notify(entries, event);
}
