import { parseSessionLog } from "../../../src/agent/session-log.ts";
import { call, printCalls } from "../calls.ts";

const texts = ["", '{"role":"user","text":"hello"}\n', "not json", '{"role":"invalid"}'];
printCalls(texts.map((text) => call("parseSessionLog", parseSessionLog, text)));
