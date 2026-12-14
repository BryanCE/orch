import { call, printCalls } from "../calls.ts";
import { detectPlexer } from "../../../src/backends/detect.ts";
import { CALLER_PANE_ENV } from "../../../src/backends/tmux/detect.ts";
import type { PlexerEnv } from "../../../src/shared/plexer-env.ts";

const cases: PlexerEnv[] = [{}, { TMUX: "/tmp/tmux-1/default,1,0", [CALLER_PANE_ENV]: "%3" }, { TMUX: "socket" }];
printCalls(cases.map((env) => call("detectPlexer", detectPlexer, env)));
