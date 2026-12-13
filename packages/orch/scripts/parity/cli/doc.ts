import { helpDocPath, readHelpDoc } from "../../../src/cli/doc.ts";
import { packageRoot } from "../../../src/util.ts";
import { call, printCalls } from "../calls.ts";
const root = packageRoot();
printCalls([call("helpDocPath", (name: string) => helpDocPath(name).slice(root.length + 1), "close"), call("readHelpDoc", (name: string) => { const doc = readHelpDoc(name); return "text" in doc ? doc : { missing: doc.missing.slice(root.length + 1) }; }, "close"), call("readHelpDoc", (name: string) => { const doc = readHelpDoc(name); return "text" in doc ? doc : { missing: doc.missing.slice(root.length + 1) }; }, "no-such-topic")]);
