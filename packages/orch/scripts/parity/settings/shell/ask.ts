#!/usr/bin/env bun
/** Records what a text prompt was submitted with: the answer when it is text that holds anything, the line otherwise. */
import { call, printCalls } from "../../calls.ts";
import { submittedText } from "../../../../src/settings/shell/ask.ts";

const submitted = (userInput: string, answer: unknown): string => submittedText({ userInput }, answer);

printCalls([
  call("SubmittedText", submitted, "prefilled", "typed"),
  call("SubmittedText", submitted, "prefilled", ""),
  call("SubmittedText", submitted, "prefilled", null),
  call("SubmittedText", submitted, "prefilled", 3),
  call("SubmittedText", submitted, "", "typed"),
]);
