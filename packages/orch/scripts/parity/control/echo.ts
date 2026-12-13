import { echoAwaited, expectEcho, forgetEchoes, heldPrompts, takeEcho, type TypedPrompt } from "../../../src/control/echo.ts";
import { call, printCalls } from "../calls.ts";

const prompt = (id: string, text: string): TypedPrompt => ({ id, kind: "run", text });
const calls = [
  call("heldPrompts", heldPrompts, "target"),
  call("expectEcho", expectEcho, "target", prompt("a", "first  prompt")),
  call("expectEcho", expectEcho, "target", prompt("b", "second")),
  call("echoAwaited", echoAwaited, "a"),
  call("takeEcho", takeEcho, "target", "first prompt"),
  call("heldPrompts", heldPrompts, "target"),
  call("takeEcho", takeEcho, "target", "not held"),
  call("forgetEchoes", forgetEchoes, "target"),
  call("heldPrompts", heldPrompts, "target"),
  call("echoAwaited", echoAwaited, "b"),
  call("takeEcho", takeEcho, "target", "none"),
];
printCalls(calls);
