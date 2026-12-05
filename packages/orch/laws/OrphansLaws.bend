# isOrphan treats roots and agents with live lease holders as non-orphans.
import Base
import ./Orphans.bend as Orphans
import ./OrphansFacts.bend as Facts

law orphans_cover_domain:
  {Orphans.inputs(Facts.orphan_rows()) == Orphans.domain() : List<String>}

law orphans_match_model:
  {Orphans.disagreements(Facts.orphan_rows()) == [] : List<String>}

law orphan_root_never:
  for holder: Orphans.OrphansHolder
  {Orphans.orphan(True{}, holder) == False{} : Bool}

law live_holder_never_orphan:
  for root: Bool
  {Orphans.orphan(root, Orphans.OrphansLive{}) == False{} : Bool}

law spawned_without_lease_is_orphan:
  {Orphans.orphan(False{}, Orphans.OrphansNoLease{}) == True{} : Bool}
