# The proof of every law in LAWS.bend and the topic laws it imports. A law over facts is worked
# out to the end, so its proof is that both sides compute to the same thing: `{==}`. A law the
# code breaks fails here, with what breaks it as the side that differs. A law over a model is
# proven by cases.
import Base
import ./LAWS.bend as Laws
import ./AgentStatesProof.bend as AgentStatesProof
import ./CallersProof.bend as CallersProof
import ./CloseProof.bend as CloseProof
import ./OrphansProof.bend as OrphansProof
import ./OperatorProof.bend as OperatorProof
import ./LayersProof.bend as LayersProof
import ./GuardSettingsProof.bend as GuardSettingsProof
import ./TasksProof.bend as TasksProof
import ./ThinkingProof.bend as ThinkingProof

def Laws.runtime_portable():
  {==}

def Laws.enums_declared_once():
  {==}

def Laws.schema_types_derived():
  {==}

def Laws.wire_guards_are_schemas():
  {==}

def Laws.schema_types_beside_schemas():
  {==}

def Laws.no_import_cycles():
  {==}

def Laws.garm_knows_no_client():
  {==}

def Laws.orch_reaches_garm_through_its_protocol():
  {==}

def Laws.garm_is_one_adapter():
  {==}

def Laws.grant_writers_are_owned():
  {==}

def Laws.settings_schema_frozen():
  {==}

def Laws.presence_schema_frozen():
  {==}
