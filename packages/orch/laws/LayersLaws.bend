# The laws of orch's grant layers: level 1 holds on its own, and garm, once it holds a signer, can
# not be stepped around by writing orch's own choice into the store.
import Base
import ./Layers.bend as Layers
import ./LayersFacts.bend as Facts

# Absence never grants: with nothing chosen, no plain approval is taken.
law unchosen_takes_no_approval:
  {Layers.plain_approves(Layers.NotChosen{}) == False{} : Bool}

# garm wins: while it holds a signer, only its signature approves, whatever orch's store says.
law garm_signer_takes_no_plain_approval:
  {Layers.plain_approves(Layers.GarmSigner{}) == False{} : Bool}

# A chosen garm whose history was deleted approves nothing: garm refuses every call.
law lost_signer_takes_no_approval:
  {Layers.plain_approves(Layers.GarmLost{}) == False{} : Bool}

law layers_cover_domain:
  {Layers.layer_inputs(Facts.layer_rows()) == Layers.layer_domain() : List<String>}

# The registry and orch's own grants do as the model says in every layer: an approval is taken only
# where the model takes it, passes its own action once and no other, is decided once, and expires.
law layers_match_model:
  {Layers.layer_disagreements(Facts.layer_rows()) == [] : List<String>}
