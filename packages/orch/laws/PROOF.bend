# The proof of every law in LAWS.bend and the topic laws it imports. A law over facts is worked
# out to the end, so its proof is that both sides compute to the same thing: `{==}`. A law the
# code breaks fails here, with what breaks it as the side that differs. A law over a model is
# proven by cases.
import Base
import ./LAWS.bend as Laws
import ./AgentStatesProof.bend as AgentStatesProof
import ./CallersProof.bend as CallersProof
import ./CloseProof.bend as CloseProof
import ./GrantsProof.bend as GrantsProof
import ./OrphansProof.bend as OrphansProof
import ./SignedGrantsProof.bend as SignedGrantsProof
import ./SignerProof.bend as SignerProof
import ./GuardSettingsProof.bend as GuardSettingsProof
import ./TasksProof.bend as TasksProof
import ./ThinkingProof.bend as ThinkingProof

def Laws.runtime_portable():
  {==}

def Laws.grant_writers_are_owned():
  {==}

def Laws.settings_schema_frozen():
  {==}

def Laws.presence_schema_frozen():
  {==}
