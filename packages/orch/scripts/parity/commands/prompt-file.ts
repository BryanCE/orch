import { contextReference, readPromptFile } from "../../../src/commands/prompt-file.ts";
import { call, printCalls } from "../calls.ts";

// Paths every machine shares: the root directory, the empty device, and a path nothing owns.
printCalls([
  call("contextReference", contextReference, "/"),
  call("contextReference", contextReference, "/dev/null"),
  call("contextReference", contextReference, "/orch-parity-nothing/missing"),
  call("readPromptFile", readPromptFile, "/dev/null"),
  call("readPromptFile", readPromptFile, "/orch-parity-nothing/missing.md"),
]);
