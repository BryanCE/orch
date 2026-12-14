#!/usr/bin/env bun
import { createModelCatalogue } from "../../../src/adapters/model-catalogue.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { writeCatalogue, readCatalogues } from "../../../src/store/catalogue-rows.ts";
import { testServices } from "../../../test/helpers/services.ts";
import { call, printCalls } from "../calls.ts";
import { storeFixture } from "../store/fixture.ts";

const dir = process.argv[2];
if (dir === undefined) throw new Error("usage: bun <parity script> <empty directory>");
const orchDir = orchDirAt(dir);
storeFixture(orchDir);
writeCatalogue(orchDir, "fixture models", { binary: "fixture@1", at: 7, stdout: "model-a\n" });
const services = testServices({ orchDir });
const catalogue = createModelCatalogue(orchDir, services.logger);
const forget = call("forget", () => {
  catalogue.forget();
  return readCatalogues(orchDir);
});
printCalls([forget]);
