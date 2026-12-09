import type { NotifyEvent } from "../protocol/notify.ts";
import type { InstallSettings } from "./settings.ts";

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
  available(settings: InstallSettings | null): boolean | Promise<boolean>;
  /** Why it cannot deliver right now though it is set up to: what it delivers through is
   *  installed and enabled here, and is not running. Null when that is not the reason. Absent
   *  for a notifier that has no such state. */
  dormant?(settings: InstallSettings | null): string | null;
  deliver(event: NotifyEvent, config: Record<string, unknown>, settings: InstallSettings | null): Promise<boolean>;
};

export interface NotifierChoice {
  id: string;
  label: string;
  available: boolean;
  remediation: string;
  requiredFields: readonly NotifierConfigField[];
}

/** The transport a delivery needs, injected so the retry loop is testable without
 *  a running plexer and without sleeping on the real clock. */
export interface NotificationIo {
  send: (args: readonly string[]) => string;
  wait: (ms: number) => void;
}
