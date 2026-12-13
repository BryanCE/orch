import { callerTmuxPane, detectTmux, insideTmux } from "../../../../src/backends/tmux/detect.ts";
import { call, printCalls } from "../../calls.ts";
import type { PlexerEnv } from "../../../../src/shared/plexer-env.ts";

const cases: PlexerEnv[] = [{}, { TMUX: "/tmp/tmux", TMUX_PANE: "%1" }, { TMUX: "socket" }];
printCalls(cases.flatMap((env) => [
  call("insideTmux", insideTmux, env),
  call("callerTmuxPane", callerTmuxPane, env),
  call("detectTmux", detectTmux, env),
]));
