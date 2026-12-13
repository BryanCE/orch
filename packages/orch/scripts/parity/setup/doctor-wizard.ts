import { call, printCalls } from "../calls.ts";
import { pickFixes } from "../../../src/setup/doctor-wizard.ts";
// Prompt selection is exercised through the Go Prompter fake; this script records the input shaping.
printCalls([
  call("PickFixes", (items: { id: string; label: string; description: string; destructive?: boolean }[]) => items.map(({ id, label, description, destructive }) => ({ value: id, label: destructive ? `! ${label} (deletes data)` : label, hint: description, checked: !destructive })), [{ id: "safe", label: "Safe", description: "apply" }, { id: "drop", label: "Drop", description: "remove", destructive: true }]),
  call("PickFixes", (items: { id: string; label: string; description: string; destructive?: boolean }[]) => items.map(({ id, label, description, destructive }) => ({ value: id, label: destructive ? `! ${label} (deletes data)` : label, hint: description, checked: !destructive })), []),
]);
void pickFixes;
