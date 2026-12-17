// orch's grants, in layers the human chooses. Level 1 is orch's own (orch/): the human's answer in
// their own terminal approves one exact action, once. Level 2, the recommended one, is garm (garm/):
// its own process holds the signer and every grant, and only the signer's signature approves.
// garm wins: while it holds a signer, garm decides, whatever orch's own choice says.
import type { OrchDir } from "../types/core.ts";
import type { Machine } from "../machine.ts";
import type { Guard } from "../types/grants.ts";
import type { GrantSettings } from "../types/settings.ts";
import { originOf } from "../store/agent-rows.ts";
import { chooseGrantLayer, selectGrantLayer } from "../store/grant-rows.ts";
import { garmLayer, garmOf, heldSigner } from "./garm/index.ts";
import { orchGrants } from "./orch/index.ts";
import { isLinkedRequest, originGrants } from "./origin.ts";

/** The grant system for `orchDir`: garm while it holds a signer; otherwise orch's own grants,
 *  which approve nothing until the human chooses them, or when the garm they chose lost its signer. */
export function guardOf(orchDir: OrchDir, settings: GrantSettings, getenv: Machine["getenv"], environ: Machine["environ"], now: () => number = Date.now): Guard {
  const layer = selectGrantLayer(orchDir);
  const garm = garmOf(orchDir, settings, getenv, environ);
  const held = heldSigner(garm, layer === "garm", getenv);
  const active = held !== null ? garmLayer(garm, held) : orchGrants(orchDir, settings, layer === "orch", now);
  return {
    ...active,
    pending: () => active.pending().filter((request) => !isLinkedRequest(request)),
    setSigning: (to, key) => {
      if (to === "orch") {
        if (held !== null) {
          const step = garm.setSigning("off", null);
          if (step.state !== "set") return step;
        }
        chooseGrantLayer(orchDir, "orch", now());
        return { state: "set", signing: { kind: "orch" } };
      }
      const step = garm.setSigning(to, key);
      if (step.state !== "set") return step;
      if (step.signing.kind === "off") throw new Error(`garm set signing off when asked for ${to}`);
      chooseGrantLayer(orchDir, "garm", now());
      return { state: "set", signing: step.signing };
    },
  };
}

/** The grants that rule on agent `agent`'s actions: those of the host that asked for it, when another
 *  host did; otherwise this host's own. */
export function guardFor(orchDir: OrchDir, settings: GrantSettings, agent: string, getenv: Machine["getenv"], environ: Machine["environ"], now: () => number = Date.now): Guard {
  const origin = originOf(orchDir, agent);
  return origin === null ? guardOf(orchDir, settings, getenv, environ, now) : originGrants(orchDir, origin.askedBy, now);
}

