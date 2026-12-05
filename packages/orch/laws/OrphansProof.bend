# Proofs of OrphansLaws.bend.
import Base
import ./Orphans.bend as Orphans
import ./OrphansLaws.bend as Laws

def Laws.orphans_cover_domain():
  {==}

def Laws.orphans_match_model():
  {==}

def Laws.orphan_root_never(holder):
  {==}

def Laws.live_holder_never_orphan(root):
  match root:
    case True{}:
      {==}
    case False{}:
      {==}

def Laws.spawned_without_lease_is_orphan():
  {==}
