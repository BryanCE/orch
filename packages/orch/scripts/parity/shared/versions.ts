import { extractVersion,compareVersions,versionInRange } from "../../../src/shared/versions.ts";
import { call,printCalls } from "../calls.ts";
printCalls([call("extractVersion",extractVersion,"tool v1.2.3-beta+build"),call("extractVersion",extractVersion,"none"),call("compareVersions",compareVersions,"1.2.3-alpha.1","1.2.3"),call("compareVersions",compareVersions,"bad","1.0.0"),call("versionInRange",versionInRange,"1.2.3"," >=1.0.0 <2.0.0 "),call("versionInRange",versionInRange,"bad",">=1.0.0"),call("versionInRange",versionInRange,"1.2.3","junk")]);
