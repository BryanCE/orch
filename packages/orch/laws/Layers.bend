# orch's grant layers, as src/grants/registry.ts picks one and src/grants/orch/ holds level 1. A plain
# approval is the operator's answer with no signature. Level 1, orch's own grants, takes one; nothing
# chosen takes none; garm with a signer takes none, even with orch's own grants written into the
# store behind it; and a chosen garm whose history was deleted takes none: garm refuses every call.
import Base

type Layer is Data:
  NotChosen{}
  OrchOwn{}
  GarmSigner{}
  GarmLost{}

# What one layer did with a plain approval of one action:
#   approved  the approval was accepted
#   spends    how many of two spends of that action passed
#   other     a spend of another action passed on it
#   again     a second decision on the same request was accepted
#   late      a spend after the approval expired passed
type LayerRow is Data:
  LayerRow{layer: Layer, approved: Bool, spends: Nat, other: Bool, again: Bool, late: Bool}

def show_layer(layer: Layer) -> String:
  match layer:
    case NotChosen{}:
      "nothing chosen"
    case OrchOwn{}:
      "orch's own grants"
    case GarmSigner{}:
      "garm with a signer, orch's own grants in the store"
    case GarmLost{}:
      "garm chosen, its history deleted"

# Whether a layer takes a plain approval.
def plain_approves(layer: Layer) -> Bool:
  match layer:
    case NotChosen{}:
      False{}
    case OrchOwn{}:
      True{}
    case GarmSigner{}:
      False{}
    case GarmLost{}:
      False{}

# An approval passes its own action once; no approval passes it at all.
def spends_of(approves: Bool) -> Nat:
  match approves:
    case True{}:
      1n
    case False{}:
      0n

def flip(b: Bool) -> Bool:
  match b:
    case True{}:
      False{}
    case False{}:
      True{}

def differs(a: Bool, b: Bool) -> Bool:
  match a:
    case True{}:
      flip(b)
    case False{}:
      b

def keep(+line: String, wrong: Bool, rest: List<String>) -> List<String>:
  match wrong:
    case True{}:
      line <> rest
    case False{}:
      rest

def check(+layer: Layer, approved: Bool, spends: Nat, other: Bool, again: Bool, late: Bool, rest: List<String>) -> List<String>:
  +name = show_layer(layer)
  +admits = plain_approves(layer)
  keep(name ++ ": a plain approval was taken or refused against the model", differs(approved, admits),
    keep(name ++ ": the approved action passed a number of times other than the model's", flip(Nat.is_eq(spends, spends_of(admits))),
      keep(name ++ ": another action passed on the approval", other,
        keep(name ++ ": a request was decided twice", again,
          keep(name ++ ": an expired approval passed", late, rest)))))

def layer_disagreements(rows: List<LayerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{LayerRow{layer, approved, spends, other, again, late}, rest}:
      check(layer, approved, spends, other, again, late, layer_disagreements(rest))

def layer_inputs(rows: List<LayerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{LayerRow{layer, _, _, _, _, _}, rest}:
      show_layer(layer) <> layer_inputs(rest)

def layer_domain() -> List<String>:
  [show_layer(NotChosen{}), show_layer(OrchOwn{}), show_layer(GarmSigner{}), show_layer(GarmLost{})]
