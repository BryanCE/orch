import { call, printCalls } from "../calls.ts";
import { detectPlexer } from "../../../src/backends/detect.ts";
import type { PlexerEnv } from "../../../src/shared/plexer-env.ts";

const cases: PlexerEnv[] = [{}, { TMUX: "/tmp/tmux-1/default,1,0", TMUX_PANE: "%3" }, { TMUX: "socket" }];
printCalls(cases.map((env) => call("detectPlexer", detectPlexer, env)));
