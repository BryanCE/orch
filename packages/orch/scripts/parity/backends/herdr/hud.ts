import { call, printCalls } from "../../calls.ts";
import { herdrHud } from "../../../../src/backends/herdr/hud.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";

const orchDir = orchDirAt("/work/project");

printCalls([
  call("paneHandle", (id: string | null) => herdrHud.paneHandle(id, orchDir), null),
  call("paneHandle", (id: string | null) => herdrHud.paneHandle(id, orchDir), "not-an-agent-id"),
  call("hudActive", (id: string | null) => herdrHud.hudActive(id, orchDir), null),
  call("hudActive", (id: string | null) => herdrHud.hudActive(id, orchDir), "not-an-agent-id"),
]);
