import { describe, expect, test } from "bun:test";
import { askOfQuestions, askOfPermission } from "../extensions/claude/asks.ts";

describe("Claude asks", () => {
  const question = { question: "Which?", options: [{ label: "One" }, { label: "Two" }] };
  test("one single-select question has indexed choices and maps its result", () => {
    const ask = askOfQuestions([question]);
    expect(ask?.question).toBe("Which?");
    expect(ask?.options).toEqual([{ id: "0", label: "One", kind: "choice" }, { id: "1", label: "Two", kind: "choice" }]);
    expect(ask?.resultOf("Two")).toEqual({ questions: [question], answers: { "Which?": "Two" } });
  });
  test("multiple questions and multi-select use text without choices", () => {
    const second = { question: "Where?", options: [{ label: "Here" }] };
    const ask = askOfQuestions([question, second]);
    expect(ask?.question).toBe("Which?\nOne\nTwo\nWhere?\nHere");
    expect(ask?.options).toEqual([]);
    expect(ask?.resultOf("answer").answers).toEqual({ "Which?": "answer", "Where?": "answer" });
    const multi = askOfQuestions([{ ...question, multiSelect: true }]);
    expect(multi?.question).toBe("Which?\nOne\nTwo");
    expect(multi?.options).toEqual([]);
  });
  test("bad shapes are not intercepted", () => {
    for (const value of [null, [], {}, [{ question: "x" }], [{ question: "x", options: [{}] }], [{ ...question, multiSelect: "yes" }]]) expect(askOfQuestions(value)).toBeUndefined();
  });
  test("permissions carry suggestions only for allow always", () => {
    const suggestions = [{ type: "addRules" }];
    const ask = askOfPermission({ tool_name: "Bash", tool_input: { command: "ls" }, permission_suggestions: suggestions }, 200);
    expect(ask.question).toBe('Claude asks to use Bash: {"command":"ls"}');
    expect(ask.options).toEqual([{ id: "allow", label: "Allow", kind: "allow-once" }, { id: "always", label: "Allow always", kind: "allow-always" }, { id: "reject", label: "Reject", kind: "reject-once" }]);
    expect(ask.decisionOf("allow")).toEqual({ behavior: "allow" });
    expect(ask.decisionOf("always")).toEqual({ behavior: "allow", updatedPermissions: suggestions });
    for (const id of ["reject", "other", null]) expect(ask.decisionOf(id)).toEqual({ behavior: "deny", message: "The lead of this orch agent rejected the call" });
  });
  test("the tool input in a permission question is cut to the number given", () => {
    const ask = askOfPermission({ tool_name: "Bash", tool_input: { command: "x".repeat(40) } }, 10);
    expect(ask.question).toBe('Claude asks to use Bash: {"comma...');
  });
  test("without suggestions only allow and reject are offered", () => {
    for (const suggestions of [undefined, []]) {
      const ask = askOfPermission({ tool_name: "Write", tool_input: {}, permission_suggestions: suggestions }, 200);
      expect(ask.options.map((option) => option.id)).toEqual(["allow", "reject"]);
      expect(ask.decisionOf("always").behavior).toBe("deny");
    }
  });
});
