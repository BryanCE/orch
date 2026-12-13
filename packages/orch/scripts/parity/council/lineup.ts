import { call, printCalls } from "../calls.ts";
import { councilLineup, memberTabs } from "../../../src/council/lineup.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";

const models: Partial<Record<AdapterId, string[]>> = {
  pi: ["anthropic/Claude-3:high", "openai/o3", "openai/o3"],
  claude: ["provider/model_name", "no symbols!!!"],
};

printCalls([
  call("councilLineup", councilLineup, "Review", models),
  call("councilLineup", councilLineup, "UPPER", {}),
  call("memberTabs", memberTabs, "council", [], 3),
  call("memberTabs", memberTabs, "council", ["a", "b", "c", "d", "e"], 2),
  call("memberTabs", memberTabs, "panel", [1, 2, 3], 3),
]);
