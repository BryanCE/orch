# Who a caller is, as src/policy/caller.ts decides it from the credential a call carries: its
# launch id, its harness session token, and the row the store holds for its process. The operator
# is proven by its own row, never assumed: a caller orch cannot place is a session.
import Base

# The launch id the credential carries.
type Launch is Data:
  LaunchNone{}       # none
  LaunchClaimed{}    # the id of an agent that claimed its launch with the session token "own"
  LaunchUnclaimed{}  # the id of an agent that never claimed its launch
  LaunchUnknown{}    # an id no agent has

# The harness session the credential carries.
type Session is Data:
  SessionNone{}      # no harness marker: a raw terminal
  SessionOwn{}       # a harness exporting the token the claimed agent claimed with
  SessionOther{}     # a harness exporting any other token

# The live row the store holds for the caller's process.
type ProcessRow is Data:
  ProcOperator{}     # registered by `orch` from a raw terminal
  ProcSession{}      # registered by a harness session
  ProcAgent{}        # an agent's own process
  ProcNone{}         # no row

type CallerKind is Data:
  KindOperator{}
  KindSession{}
  KindAgent{}

# One credential shape, and the kind callerKindOf gave it.
type CallerRow is Data:
  CallerRow{launch: Launch, session: Session, process: ProcessRow, kind: CallerKind}

def kind_of_row(process: ProcessRow) -> CallerKind:
  match process:
    case ProcOperator{}:
      KindOperator{}
    case ProcSession{}:
      KindSession{}
    case ProcAgent{}:
      KindAgent{}
    case ProcNone{}:
      KindSession{}

# A raw terminal with no launch id is what the store says its process is.
def unlaunched(session: Session, process: ProcessRow) -> CallerKind:
  match session:
    case SessionNone{}:
      kind_of_row(process)
    case SessionOwn{}:
      KindSession{}
    case SessionOther{}:
      KindSession{}

# A launch id makes an agent only with the session token its launch was claimed with.
def claimed(session: Session) -> CallerKind:
  match session:
    case SessionOwn{}:
      KindAgent{}
    case SessionNone{}:
      KindSession{}
    case SessionOther{}:
      KindSession{}

def kind_of(launch: Launch, session: Session, process: ProcessRow) -> CallerKind:
  match launch:
    case LaunchNone{}:
      unlaunched(session, process)
    case LaunchClaimed{}:
      claimed(session)
    case LaunchUnclaimed{}:
      KindSession{}
    case LaunchUnknown{}:
      KindSession{}

def is_operator(kind: CallerKind) -> Bool:
  match kind:
    case KindOperator{}:
      True{}
    case KindSession{}:
      False{}
    case KindAgent{}:
      False{}

def no_launch(launch: Launch) -> Bool:
  match launch:
    case LaunchNone{}:
      True{}
    case _:
      False{}

def no_session(session: Session) -> Bool:
  match session:
    case SessionNone{}:
      True{}
    case _:
      False{}

def operator_row(process: ProcessRow) -> Bool:
  match process:
    case ProcOperator{}:
      True{}
    case _:
      False{}

# ── Conformance ────────────────────────────────────────────────────────────────────────────

def show_launch(launch: Launch) -> String:
  match launch:
    case LaunchNone{}:
      "no launch"
    case LaunchClaimed{}:
      "claimed launch"
    case LaunchUnclaimed{}:
      "unclaimed launch"
    case LaunchUnknown{}:
      "unknown launch"

def show_session(session: Session) -> String:
  match session:
    case SessionNone{}:
      "no session"
    case SessionOwn{}:
      "own token"
    case SessionOther{}:
      "other token"

def show_process(process: ProcessRow) -> String:
  match process:
    case ProcOperator{}:
      "operator row"
    case ProcSession{}:
      "session row"
    case ProcAgent{}:
      "agent row"
    case ProcNone{}:
      "no row"

def show_kind(kind: CallerKind) -> String:
  match kind:
    case KindOperator{}:
      "operator"
    case KindSession{}:
      "session"
    case KindAgent{}:
      "agent"

def show_input(launch: Launch, session: Session, process: ProcessRow) -> String:
  show_launch(launch) ++ ", " ++ show_session(session) ++ ", " ++ show_process(process)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+launch: Launch, +session: Session, +process: ProcessRow, got_kind: CallerKind, rest: List<String>) -> List<String>:
  +want = show_kind(kind_of(launch, session, process))
  +got = show_kind(got_kind)
  keep(show_input(launch, session, process) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<CallerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{CallerRow{launch, session, process, got_kind}, rest}:
      check_row(launch, session, process, got_kind, disagreements(rest))

def inputs(rows: List<CallerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{CallerRow{launch, session, process, _}, rest}:
      show_input(launch, session, process) <> inputs(rest)

def domain_processes(+launch: Launch, +session: Session, xs: List<ProcessRow>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{process, rest}:
      show_input(launch, session, process) <> domain_processes(launch, session, rest)

def processes() -> List<ProcessRow>:
  [ProcOperator{}, ProcSession{}, ProcAgent{}, ProcNone{}]

def domain_sessions(+launch: Launch, xs: List<Session>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{session, rest}:
      List.append(&1, String, domain_processes(launch, session, processes()), domain_sessions(launch, rest))

def sessions() -> List<Session>:
  [SessionNone{}, SessionOwn{}, SessionOther{}]

def domain_launches(xs: List<Launch>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{launch, rest}:
      List.append(&1, String, domain_sessions(launch, sessions()), domain_launches(rest))

# Every launch, with every session, from every process row.
def domain() -> List<String>:
  domain_launches([LaunchNone{}, LaunchClaimed{}, LaunchUnclaimed{}, LaunchUnknown{}])
