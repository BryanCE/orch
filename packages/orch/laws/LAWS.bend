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
import ./SignedGrantsLaws.bend as SignedGrantsLaws
import ./OperatorLaws.bend as OperatorLaws
import ./GuardSettingsLaws.bend as GuardSettingsLaws
import ./TasksLaws.bend as TasksLaws
import ./ThinkingLaws.bend as ThinkingLaws

# Rule 6: runtime code names no `Bun.*` API and imports no `bun:*` module.
law runtime_portable:
  {Facts.bun_api_uses() == [] : List<String>}

# orch-guard is reached in exactly these places: the CLI's PIN prompt runs its binary, and these
# server modules ask it through a Guard. A new caller is a change to this list, made on purpose.
law grant_writers_are_owned:
  {Facts.grant_writer_calls() == [
    "guardBinary: src/cli/guard.ts",
    "guardOf: src/daemon/server/doctor/grant-signing.ts",
    "guardOf: src/daemon/server/handlers/command-lock.ts",
    "guardOf: src/daemon/server/handlers/grant-signer.ts",
    "guardOf: src/daemon/server/handlers/grant.ts",
    "guardOf: src/daemon/server/home.ts",
    "guardOf: src/daemon/server/spawn/index.ts",
    "guardOf: src/daemon/server/spawn/viewers.ts",
  ] : List<String>}

# Rule 14: the settings and presence schema versions stay 1.
law settings_schema_frozen:
  {Facts.settings_schema() == 1n : Nat}

law presence_schema_frozen:
  {Facts.presence_schema() == 1n : Nat}
