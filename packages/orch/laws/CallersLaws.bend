# The laws of caller identity: callerKindOf answers what Callers.bend answers for every credential
# shape, and the model never makes anyone the operator without proof.
import Base
import ./Callers.bend as Callers
import ./CallersFacts.bend as Facts

law callers_cover_domain:
  {Callers.inputs(Facts.caller_rows()) == Callers.domain() : List<String>}

law callers_match_model:
  {Callers.disagreements(Facts.caller_rows()) == [] : List<String>}

# The operator is exactly a raw terminal, no launch id and no harness, whose process the store
# filed as the operator.
law operator_is_proven:
  for launch: Callers.Launch
  for session: Callers.Session
  for process: Callers.ProcessRow
  {Callers.is_operator(Callers.kind_of(launch, session, process)) == Bool.and(Callers.no_launch(launch), Bool.and(Callers.no_session(session), Callers.operator_row(process))) : Bool}

# A caller with no row is never the operator, whatever else it carries.
law operator_never_by_default:
  for launch: Callers.Launch
  for session: Callers.Session
  {Callers.is_operator(Callers.kind_of(launch, session, Callers.ProcNone{})) == False{} : Bool}

# A launch id makes an agent only with the session token its launch was claimed with: an unclaimed
# launch never does, and a claimed one without its token never does.
law launch_needs_its_claim:
  for session: Callers.Session
  for process: Callers.ProcessRow
  {Callers.kind_of(Callers.LaunchUnclaimed{}, session, process) == Callers.KindSession{} : Callers.CallerKind}

law launch_needs_its_token:
  for process: Callers.ProcessRow
  {Callers.kind_of(Callers.LaunchClaimed{}, Callers.SessionOther{}, process) == Callers.KindSession{} : Callers.CallerKind}

# A session registers from every state the store can hold for its token: its live agent again,
# or a new agent when there is none or it ended. Registering never fails.
law registrations_cover_domain:
  {Callers.register_inputs(Facts.register_rows()) == Callers.register_domain() : List<String>}

law registrations_match_model:
  {Callers.register_disagreements(Facts.register_rows()) == [] : List<String>}

law registering_never_fails:
  for prior: Callers.Prior
  {Callers.registered(Callers.register(prior)) == True{} : Bool}
