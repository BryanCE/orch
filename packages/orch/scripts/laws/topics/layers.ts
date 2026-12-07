/** Facts about orch's grant layers: each layer set up in a fresh orch dir, then asked to take a
 *  plain approval of one action, spend it twice, spend another action on it, decide it again, and
 *  pass an approval after it expired. Rows in laws/Layers.bend's domain order. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { garmDir } from "../../../src/grants/garm/binary.ts";
import { guardOf } from "../../../src/grants/registry.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { chooseGrantLayer } from "../../../src/store/grant-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { Guard } from "../../../src/types/grants.ts";
import type { EnrolledKey, GrantAction } from "../../../src/types/store.ts";
import { useDevGarm } from "../../garm-dev.ts";
import { bendBool, bendDef, bendList, bendNat, type FactsFile } from "../bend.ts";

const LAYERS = ["not-chosen", "orch", "garm-signer", "garm-lost"] as const;
type Layer = (typeof LAYERS)[number];
const LAYER_TERMS: Record<Layer, string> = { "not-chosen": "Layers.NotChosen{}", orch: "Layers.OrchOwn{}", "garm-signer": "Layers.GarmSigner{}", "garm-lost": "Layers.GarmLost{}" };

/** A key garm holds as the signer. No plain approval reaches a signature check. */
const KEY: EnrolledKey = { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: "AAAA", always_verified: true };
const T0 = 1_000_000;
const GRANTS = SETTINGS_DEFAULTS.grants;

function action(name: string): GrantAction {
  return { kind: "command.run", params: { probe: name } };
}

/** Set `layer` up in `dir`, as the human would, or as an agent writing the store would. */
function setUp(dir: OrchDir, layer: Layer): void {
  const guard = guardOf(dir, GRANTS, () => T0);
  if (layer === "orch") guard.setSigning("orch", null);
  if (layer === "garm-signer" || layer === "garm-lost") guard.setSigning("tpm", KEY);
  if (layer === "garm-signer") chooseGrantLayer(dir, "orch", T0);
  if (layer === "garm-lost") rmSync(garmDir(dir), { recursive: true, force: true });
}

function taken(attempt: () => unknown): boolean {
  try {
    attempt();
    return true;
  } catch {
    return false;
  }
}

/** The grants for `dir` at `now`, or null when the layer refuses to answer at all: a garm whose
 *  history was tampered with refuses every call, and then nothing passes. */
function guardAt(dir: OrchDir, now: number): Guard | null {
  try {
    return guardOf(dir, GRANTS, () => now);
  } catch {
    return null;
  }
}

function layerRow(layer: Layer): string {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-layers-")));
  try {
    setUp(dir, layer);
    const guard = guardAt(dir, T0);
    if (guard === null) return `Layers.LayerRow{${LAYER_TERMS[layer]}, False{}, 0n, False{}, False{}, False{}}`;
    const id = guard.request(action("this"), null, false).id;
    const approved = taken(() => guard.approve(id));
    const spends = [guard.spend(action("this"), null), guard.spend(action("this"), null)].filter(Boolean).length;
    const other = guard.spend(action("other"), null);
    const again = taken(() => guard.approve(id));
    const lateId = guard.request(action("late"), null, false).id;
    taken(() => guard.approve(lateId));
    const late = guardAt(dir, T0 + GRANTS.approval_ttl_ms + 1)?.spend(action("late"), null) ?? false;
    return `Layers.LayerRow{${LAYER_TERMS[layer]}, ${bendBool(approved)}, ${bendNat(spends)}, ${bendBool(other)}, ${bendBool(again)}, ${bendBool(late)}}`;
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}

export function facts(): FactsFile {
  useDevGarm();
  return {
    topic: "Layers",
    defs: [bendDef("Each grant layer asked to take a plain approval, spend it, and pass what it must not.", "layer_rows", "List<Layers.LayerRow>", bendList(LAYERS.map(layerRow)))],
  };
}
