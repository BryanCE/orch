import { call, printCalls } from "../../calls.ts";
import { questionsChanged, nextQuestionChange } from "../../../../src/daemon/server/question-waiters.ts";

async function main() {
  const calls = [call("QuestionsChanged", questionsChanged, "agent-a")];
  await nextQuestionChange("agent-a", 0);
  calls.push(call("NextQuestionChange", () => null, "agent-a", 0));
  printCalls(calls);
}
void main();
