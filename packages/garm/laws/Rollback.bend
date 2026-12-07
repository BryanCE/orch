# garm's history against tampering (src/history.rs, src/anchor.rs). Its keep, apart from the
# history, holds the key that seals every line and the mark of how far garm wrote. A line garm did
# not seal is refused; a history cut short, copied back from before a write, or deleted falls behind
# the mark and is refused; a write the mark never heard of, cut off by a crash, is taken and moves
# the mark. Taken or refused, a spent approval never passes again.
import Base

type Tamper is Data:
  Untouched{}
  CutTail{}
  CopyBack{}
  Deleted{}
  Forged{}
  Crash{}

# What garm did with a history whose approval was spent, after `tamper`: whether it opened it, and
# whether the spent approval passed a second time.
type RollbackRow is Data:
  RollbackRow{tamper: Tamper, opened: Bool, spent_again: Bool}

def show_tamper(tamper: Tamper) -> String:
  match tamper:
    case Untouched{}:
      "untouched"
    case CutTail{}:
      "its last line cut"
    case CopyBack{}:
      "copied back from before the spend"
    case Deleted{}:
      "deleted"
    case Forged{}:
      "a line garm did not seal added"
    case Crash{}:
      "a crash before the mark moved"

# Whether garm opens the history.
def opens(tamper: Tamper) -> Bool:
  match tamper:
    case Untouched{}:
      True{}
    case CutTail{}:
      False{}
    case CopyBack{}:
      False{}
    case Deleted{}:
      False{}
    case Forged{}:
      False{}
    case Crash{}:
      True{}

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

def check(+tamper: Tamper, opened: Bool, spent_again: Bool, rest: List<String>) -> List<String>:
  +name = show_tamper(tamper)
  keep(name ++ ": garm opened or refused it against the model", differs(opened, opens(tamper)),
    keep(name ++ ": the spent approval passed again", spent_again, rest))

def rollback_disagreements(rows: List<RollbackRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{RollbackRow{tamper, opened, spent_again}, rest}:
      check(tamper, opened, spent_again, rollback_disagreements(rest))

def rollback_inputs(rows: List<RollbackRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{RollbackRow{tamper, _, _}, rest}:
      show_tamper(tamper) <> rollback_inputs(rest)

def rollback_domain() -> List<String>:
  [show_tamper(Untouched{}), show_tamper(CutTail{}), show_tamper(CopyBack{}), show_tamper(Deleted{}), show_tamper(Forged{}), show_tamper(Crash{})]
