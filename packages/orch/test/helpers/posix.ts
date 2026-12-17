import { test } from "bun:test";

/** A test of a file mode. NTFS carries no owner/group/other bits (statSync reports 0o666 whatever
 *  chmod did), so a mode is a POSIX fact, asserted on every POSIX run. */
export const posixOnlyTest = test.skipIf(process.platform === "win32");
