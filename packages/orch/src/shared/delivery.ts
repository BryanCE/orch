import type { JsonRecord } from "../types/core.ts";
import type { DeliveryAck } from "../types/control.ts";

export type DeliveryAction = "dispatch" | "message" | "answer" | "pipe" | "task";

export interface Delivery {
  readonly target: string;
  readonly name: string;
  readonly action: DeliveryAction;
  readonly id: string;
  readonly ack: DeliveryAck;
}

export function deliveryLine(delivery: Delivery, suffix = ""): string {
  const { name } = delivery;
  const write = `(${delivery.action} ${delivery.id})`;
  switch (delivery.ack) {
    case "sent":
      return `Sent to ${name} ${write}: ${name} sends no receipt, so orch cannot confirm it read it${suffix}`;
    case "queued":
      return `Delivered to ${name} ${write}: ${name} took it from its outbox; orch monitor shows it start${suffix}`;
    default: {
      const exhaustive: never = delivery.ack;
      return exhaustive;
    }
  }
}

export function writeDelivery(delivery: Delivery, options: { json: boolean; suffix?: string }): void {
  if (options.json) {
    const record: JsonRecord = {
      target: delivery.target,
      name: delivery.name,
      action: delivery.action,
      id: delivery.id,
      ack: delivery.ack,
    };
    process.stdout.write(`${JSON.stringify(record)}\n`);
    return;
  }
  process.stdout.write(`${deliveryLine(delivery, options.suffix)}\n`);
}
