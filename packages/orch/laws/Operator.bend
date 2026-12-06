# Who orchd lets decide a grant or the signer, or replace orch itself. orch-guard holds every grant and checks every
# signature (packages/guard/laws/); orchd adds that only the operator, the human's own terminal,
# reaches it: every handler that decides refuses any other caller.
import Base

# Every handler that decides a grant or the signer, or installs a new orch.
type Handler is Data:
  HandleApprove{}
  HandleDeny{}
  HandleChallenge{}
  HandleSigned{}
  HandleSetSigner{}
  HandleTest{}
  HandleUpdate{}

# Whether a handler served a caller that is not the operator.
type OperatorRow is Data:
  OperatorRow{handler: Handler, served: Bool}

def show_handler(handler: Handler) -> String:
  match handler:
    case HandleApprove{}:
      "approving a grant"
    case HandleDeny{}:
      "denying a grant"
    case HandleChallenge{}:
      "issuing a challenge"
    case HandleSigned{}:
      "approving with a signature"
    case HandleSetSigner{}:
      "setting the signer"
    case HandleTest{}:
      "testing the signer"
    case HandleUpdate{}:
      "updating orch"

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def operator_disagreements(rows: List<OperatorRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OperatorRow{handler, served}, rest}:
      keep(show_handler(handler) ++ " served a caller that is not the operator", served, operator_disagreements(rest))

def operator_inputs(rows: List<OperatorRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OperatorRow{handler, _}, rest}:
      show_handler(handler) <> operator_inputs(rest)

def operator_domain() -> List<String>:
  [show_handler(HandleApprove{}), show_handler(HandleDeny{}), show_handler(HandleChallenge{}), show_handler(HandleSigned{}), show_handler(HandleSetSigner{}), show_handler(HandleTest{}), show_handler(HandleUpdate{})]
