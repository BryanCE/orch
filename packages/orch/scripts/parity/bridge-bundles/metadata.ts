import { EXTENSION_NAMES, EXTENSION_SOURCE_DIR, extensionBundlePath } from "../../../src/bridge-bundles/metadata.ts";
import { call, printCalls } from "../calls.ts";
import type { ExtensionName } from "../../../src/types/core.ts";

printCalls([
  call("extensionBundlePath", extensionBundlePath, "/pkg", "pi-bridge" satisfies ExtensionName),
  call("extensionBundlePath", extensionBundlePath, "/pkg", "omp-bridge" satisfies ExtensionName),
  call("extensionNames", () => EXTENSION_NAMES),
  call("extensionSourceDir", () => EXTENSION_SOURCE_DIR),
]);
