import { call, callAsync, printCalls } from "../calls.ts";
import { opencodeDriver } from "../../../src/adapters/opencode-driver.ts";
import { fakePipes } from "../../../test/helpers/fake-pipes.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { OpencodeServerOwner } from "../../../src/adapters/opencode-server.ts";

const driver = opencodeDriver(new OpencodeServerOwner());

printCalls([
  call("SharesSessions", () => driver.sharesSessions),
  await callAsync("Reopens", () => driver.reopens(fakePipes().provider, settingsFixtureValue())),
]);
