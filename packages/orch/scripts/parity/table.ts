import { renderTable } from "../../src/table.ts";
import { call, printCalls } from "./calls.ts";

printCalls([
  call("renderTable", renderTable, ["Name", "Value"], [], []),
  call("renderTable", renderTable, ["Long header"], [["long value"]], [3]),
  call("renderTable", renderTable, ["A", "B"], [["one"]], []),
  call("renderTable", renderTable, ["City"], [["café"]], []),
  call("renderTable", renderTable, ["A", "B", "C"], [["x", "y", ""]], []),
]);
