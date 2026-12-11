# The laws orch's code is held to. Each states a rule from CLAUDE.md, or a property of a
# decision the code makes, over facts scripts/laws/facts.ts reads from the code. The code changes
# until every law holds, never a law to fit the code. PROOF.bend proves each one, and `bun check`
# fails while any is false, printing what breaks it.
#
# A topic keeps its model in <Topic>.bend, its laws in <Topic>Laws.bend and their proofs in
# <Topic>Proof.bend. scripts/laws/topics/<topic>.ts writes its facts to <Topic>Facts.bend.
import Base
import ./Facts.bend as Facts
import ./AgentStatesLaws.bend as AgentStatesLaws
import ./CallersLaws.bend as CallersLaws
import ./CloseLaws.bend as CloseLaws
import ./OrphansLaws.bend as OrphansLaws
import ./OperatorLaws.bend as OperatorLaws
import ./LayersLaws.bend as LayersLaws
import ./GuardSettingsLaws.bend as GuardSettingsLaws
import ./TasksLaws.bend as TasksLaws
import ./ThinkingLaws.bend as ThinkingLaws

# Rule 6: runtime code names no `Bun.*` API and imports no `bun:*` module.
law runtime_portable:
  {Facts.bun_api_uses() == [] : List<String>}

# garm is its own tool, and orch one of its clients. garm names no client: no line of its code,
# tests, laws or docs mentions orch or one of orch's action kinds, so it stays usable by anything.
law garm_knows_no_client:
  {Facts.garm_client_mentions() == [] : List<String>}

# orch reaches garm only through garm's command line and protocol: the one thing it knows of garm's
# insides is the folder variable it sets, in garm's adapter. It never reads garm's history or keys,
# names its package, or depends on it.
law orch_reaches_garm_through_its_protocol:
  {Facts.garm_insides() == ["GARM_DIR: src/grants/garm/binary.ts"] : List<String>}

# garm is one grant adapter, in src/grants/garm/, behind the grants port (src/types/grants.ts). Only
# the registry that picks a layer and the CLI's signer flow, which runs garm's PIN prompt, reach it;
# orch's core reaches grants through the port alone, so another layer swaps in without touching it.
law garm_is_one_adapter:
  {Facts.garm_importers() == ["src/commands/signer.ts", "src/grants/registry.ts"] : List<String>}

# Grants are reached in exactly these places: garm's adapter and PIN prompt run its binary, and these
# server modules ask the registry for a Guard: the tool gate asks for the one that rules on its agent. A command's grant is the tool gate's alone: `orch lock`
# keeps holders apart and never reaches a grant. A new caller is a change to this list, made on purpose.
law grant_writers_are_owned:
  {Facts.grant_writer_calls() == [
    "garmBinary: src/grants/garm/index.ts",
    "garmBinary: src/grants/garm/terminal.ts",
    "guardFor: src/daemon/server/handlers/tool-gate.ts",
    "guardOf: src/daemon/server/doctor/grant-signing.ts",
    "guardOf: src/daemon/server/handlers/grant-linked.ts",
    "guardOf: src/daemon/server/handlers/grant-signer.ts",
    "guardOf: src/daemon/server/handlers/grant.ts",
    "guardOf: src/daemon/server/home.ts",
    "guardOf: src/daemon/server/spawn/index.ts",
    "guardOf: src/daemon/server/spawn/viewers.ts",
  ] : List<String>}

# Each value list has one zod enum, declared in src/protocol/enums.ts with its name. A second build
# is a second schema: the export inlines a copy per place, and Go declares a type per copy.
law enums_declared_once:
  {Facts.enum_builds_outside_home() == [] : List<String>}

# A wire type is its schema's type: `type T = z.infer<typeof SCHEMA>`. A hand-written interface
# beside the schema is a second definition, and `satisfies` checks it in one direction only.
law schema_types_derived:
  {Facts.schema_type_pairs() == [] : List<String>}

# A schema is the one check of its shape: `SCHEMA.safeParse` at the seam. A hand-written guard for
# a schema's type is a second check that drifts from it.
law wire_guards_are_schemas:
  {Facts.schema_guards() == [] : List<String>}

# A schema's type is declared in the schema's own file: one module owns the shape and its type.
law schema_types_beside_schemas:
  {Facts.schema_types_away() == [] : List<String>}

# No module loads another that loads it back. In a cycle one module runs before the other has
# finished, so a `const` it reads is uninitialised and the process fails at load.
law no_import_cycles:
  {Facts.import_cycles() == [] : List<String>}

# Rule 14: the settings and presence schema versions stay 1.
law settings_schema_frozen:
  {Facts.settings_schema() == 1n : Nat}

law presence_schema_frozen:
  {Facts.presence_schema() == 1n : Nat}
