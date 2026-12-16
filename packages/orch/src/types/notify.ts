import type { NotifyEvent } from "../protocol/notify.ts";
import type { GlobalSettings } from "./settings.ts";

/** A required configuration value collected for a notifier. */
export interface NotifierConfigField {
  /** Config key used by the notifier. */
  name: string;
  /** Human-readable prompt/label for the key. */
  label: string;
  description?: string;
  /** Whether setup and doctor should redact this value. */
  secret?: boolean;
};

/** Host-integration metadata kept separate from delivery behavior. */
export interface NotifierMetadata {
  requiredConfig: readonly NotifierConfigField[];
  description?: string;
};

/** Canonical host-integration contract. */
export interface Notifier {
  id: string;
  label: string;
  remediation?: string;
  metadata: NotifierMetadata;
  /** A rejected availability probe is treated as unavailable by the registry. */
  available(settings: GlobalSettings | null): boolean | Promise<boolean>;
  /** Why it cannot deliver right now though it is set up to: what it delivers through is
   *  installed and enabled here, and is not running. Null when that is not the reason. Absent
   *  for a notifier that has no such state. */
  dormant?(settings: GlobalSettings | null): Promise<string | null>;
  deliver(event: NotifyEvent, config: Record<string, unknown>, settings: GlobalSettings): Promise<boolean>;
};


/** The transport a delivery needs, injected so a delivery is testable without a running plexer. */
export interface NotificationIo {
  send: (args: readonly string[]) => Promise<string>;
  /** Stands in for the retry module's sleep between two tries, so a test does not wait on the real clock. */
  wait?: (ms: number) => Promise<void>;
}
