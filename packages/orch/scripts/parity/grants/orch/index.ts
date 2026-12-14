import { call, printCalls } from "../../calls.ts";
import { orchGrants } from "../../../../src/grants/orch/index.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { settingsValues } from "../../../../src/settings/read.ts";

const orchDir = orchDirAt("/unused");
const settings = settingsValues({}).grants;
const now = (): number => 10;

printCalls([
  ...[true, false].flatMap((chosen) => [
    call("orchGrants.signing", (value: boolean) => orchGrants(orchDir, settings, value, now).signing(), chosen),
    call("orchGrants.signer", (value: boolean) => orchGrants(orchDir, settings, value, now).signer(), chosen),
    call("orchGrants.challenge", (value: boolean) => orchGrants(orchDir, settings, value, now).challenge("req"), chosen),
    call("orchGrants.approveSigned", (value: boolean) => orchGrants(orchDir, settings, value, now).approveSigned("req", "nonce", "sig"), chosen),
  ]),
]);
