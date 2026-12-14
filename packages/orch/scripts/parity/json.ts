import { call, printCalls } from "./calls.ts";

printCalls([call("stringify", (text: string) => JSON.stringify(text), "a b c<&>\\u2028")]);
