import { call, printCalls } from "../../calls.ts";
import { refuseModelChange } from "../../../../src/commands/spawn/models.ts";

const calls = [
  call("refuseModelChange", refuseModelChange, "claude", { takesModel: true }, "opus", "sonnet"),
  call("refuseModelChange", refuseModelChange, "claude", { takesModel: false }, null, "sonnet"),
  call("refuseModelChange", refuseModelChange, "claude", { takesModel: false }, "", "sonnet"),
  call("refuseModelChange", refuseModelChange, "claude", { takesModel: false }, "opus", "opus"),
  call("refuseModelChange", refuseModelChange, "claude", { takesModel: false }, "opus", "sonnet"),
  call("refuseModelChange", refuseModelChange, "pi", { takesModel: false }, "旧模型", "新模型"),
];

printCalls(calls);
