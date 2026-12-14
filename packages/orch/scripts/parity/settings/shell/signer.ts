#!/usr/bin/env bun
/** Records the signer row's edit, driven by a script of keys: the shown choice picked again, a new
 *  choice set, a set that fails, a pick from each shown choice, and a cancel. */
import { callAsync, printCalls } from "../../calls.ts";
import { editSigner } from "../../../../src/settings/shell/signer.ts";
import { GRANT_SIGNER_KEY, type SignerRow } from "../../../../src/settings/shell/signer-row.ts";
import type { SigningChoice } from "../../../../src/types/store.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const BASE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';
const FAILURE = "signer failed";

async function edit(shown: SignerRow["shown"], fails: boolean, keys: readonly string[]): Promise<Driven & { set: SigningChoice[] }> {
  const set: SigningChoice[] = [];
  const signer: SignerRow = {
    shown,
    set: (choice) => {
      set.push(choice);
      return fails ? Promise.reject(new Error(FAILURE)) : Promise.resolve("signer set");
    },
  };
  const result = await driven(layersOver(BASE, { signer }), GRANT_SIGNER_KEY, keys, (session) => editSigner(session));
  return { ...result, set };
}

printCalls([
  await callAsync("EditSigner", edit, "orch", false, ["return"]),
  await callAsync("EditSigner", edit, "orch", false, ["down", "return", "return"]),
  await callAsync("EditSigner", edit, "orch", true, ["down", "return", "return"]),
  await callAsync("EditSigner", edit, "orch", false, ["escape"]),
  await callAsync("EditSigner", edit, "orch", false, ["ctrl+c"]),
  await callAsync("EditSigner", edit, "tpm", false, ["return"]),
  await callAsync("EditSigner", edit, "tpm", false, ["up", "return", "return"]),
  await callAsync("EditSigner", edit, "pin", false, ["down", "return", "return"]),
  await callAsync("EditSigner", edit, "not chosen", false, ["return", "return"]),
  await callAsync("EditSigner", edit, "not chosen", false, ["down", "down", "down", "down", "return", "return"]),
]);
