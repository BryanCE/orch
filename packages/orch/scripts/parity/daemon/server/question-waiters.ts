import { call, printCalls } from "../../calls.ts";
import { questionsChanged, nextQuestionChange } from "../../../../src/daemon/server/question-waiters.ts";

async function main() {
  const calls = [call("QuestionsChanged", questionsChanged, "agent-a")];
  const waiting = call("NextQuestionChange", nextQuestionChange, "agent-a", 0);
  await waiting.result;
  calls.push(waiting);
  printCalls(calls);
}
void main();
