import { call, printCalls } from "../calls.ts";
import { isFormId, nativeForm, offersForm } from "../../../src/types/form.ts";

printCalls([
  call("isFormId", isFormId, "tui"),
  call("isFormId", isFormId, "bad"),
  call("nativeForm", nativeForm, ["none", "pipes"]),
  call("nativeForm", nativeForm, []),
  call("offersForm", offersForm, ["pipes"], "acp"),
  call("offersForm", offersForm, ["terminal"], "server"),
]);
