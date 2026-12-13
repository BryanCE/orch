import { call, printCalls } from "../calls.ts";
import { notifierPromptOptions } from "../../../src/setup/wizard.ts";
import type { NotifierChoice } from "../../../src/protocol/shapes/machine.ts";

const choices: NotifierChoice[] = [
  { id: "desktop", label: "Desktop", available: true, remediation: "", requiredFields: [] },
  { id: "webhook", label: "Webhook", available: false, remediation: "Configure a URL", requiredFields: [] },
];

printCalls([call("NotifierPromptOptions", notifierPromptOptions, choices)]);
