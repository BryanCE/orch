import type { DeliveryWait, WriteAck } from "../types/control.ts";

const pending = new Map<string, () => void>();

/** Settle a delivery only when its reader acknowledges the request id. */
export function acknowledgeDelivery(id: string): void {
  pending.get(id)?.();
}

/** Register before sending so an immediate acknowledgement cannot be missed. */
export async function confirmDelivery(
  id: string,
  timeoutMs: number,
  send: () => Promise<WriteAck>,
): Promise<DeliveryWait> {
  let acknowledged = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const received = new Promise<"acknowledged">((resolve) => {
    pending.set(id, () => {
      acknowledged = true;
      resolve("acknowledged");
    });
  });
  try {
    const ack = await send();
    if (!acknowledged && ack === "queued") return "queued";
    if (!acknowledged && ack === "none") return "sent";
    const timedOut = new Promise<"timed-out">((resolve) => {
      timer = setTimeout(() => { resolve("timed-out"); }, timeoutMs);
    });
    return await Promise.race([received, timedOut]);
  } finally {
    clearTimeout(timer);
    pending.delete(id);
  }
}
