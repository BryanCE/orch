import { call, printCalls } from "../../calls.ts";
import { compareVersions, extractVersion, versionInRange } from "../../../../src/shared/versions.ts";

const calls = [
  call("extractVersion", extractVersion, "tmux 3.4.1"),
  call("extractVersion", extractVersion, "v1.2.3"),
  call("extractVersion", extractVersion, "工具 version 10.20.30-rc.1"),
  call("extractVersion", extractVersion, "no version here"),
  call("extractVersion", extractVersion, "1.2"),
  call("extractVersion", extractVersion, "tool\u000b1.2.3"),
  call("extractVersion", extractVersion, "x 1.2.3"),
  call("compareVersions", compareVersions, "1.2.3", "1.2.3"),
  call("compareVersions", compareVersions, "﻿1.2.3", "1.2.3"),
  call("compareVersions", compareVersions, "1.2.3\u0085", "1.2.3"),
  call("compareVersions", compareVersions, "1.0.0-01.a", "1.0.0-1.b"),
  call("compareVersions", compareVersions, "v1.2.3+build.7", "1.2.3"),
  call("compareVersions", compareVersions, "1.4.0", "1.2.0"),
  call("compareVersions", compareVersions, "1.0.0-alpha.2", "1.0.0-alpha.5"),
  call("compareVersions", compareVersions, "1.0.0-alpha", "1.0.0"),
  call("compareVersions", compareVersions, "bad", "1.0.0"),
  call("compareVersions", compareVersions, "1.0.0", "bad"),
  call("versionInRange", versionInRange, "1.2.3", ""),
  call("versionInRange", versionInRange, "1.2.3", ">=1.0.0 <2.0.0"),
  call("versionInRange", versionInRange, "v2.0.0", "<=v2.0.0"),
  call("versionInRange", versionInRange, "1.2.3", ">1.2.3"),
  call("versionInRange", versionInRange, "1.2.3", "1.2.4"),
  call("versionInRange", versionInRange, "bad", ""),
  call("versionInRange", versionInRange, "1.2.3", "not-a-range"),
  call("versionInRange", versionInRange, "﻿1.2.3", ""),
  call("versionInRange", versionInRange, "1.2.3", "﻿>=1.0.0"),
  call("versionInRange", versionInRange, "1.2.3", "\u0085>=1.0.0"),
];

printCalls(calls);
