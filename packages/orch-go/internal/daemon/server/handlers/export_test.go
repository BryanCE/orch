package handlers

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
)

var XAbortHint = abortHint
var XAcceptTextWrite = acceptTextWrite
var XActOnWorktreeHere = actOnWorktreeHere

type XAgentHostActs[T any] = agentHostActs[T]

var XAnsweredFor = answeredFor
var XApproveFor = approveFor
var XApproveSignedFor = approveSignedFor
var XAwaitScreen = awaitScreen
var XChallengeFor = challengeFor
var XConfirmTextWrite = confirmTextWrite
var XContainsString = containsString
var XDbOf = dbOf
var XDeliverWrite = deliverWrite
var XDeliveryAck = deliveryAck
var XDetachAgent = detachAgent
var XDrivableHome = drivableHome
var XDriveWaitMs = driveWaitMs
var XExitReason = exitReason

type XFormRestart = formRestart

var XFormRoleOf = formRoleOf
var XGroupOf = groupOf
var XHeldBy = heldBy
var XHeldScreenHandlers = heldScreenHandlers
var XLifecycleHere = lifecycleHere

type XLockPublish = lockPublish

var XLoginEnded = loginEnded

type XMessageBody = messageBody

var XMessageHere = messageHere

type XMessageSent = messageSent

var XOperatorsRequest = operatorsRequest
var XPendingRequest = pendingRequest
var XProcessHere = processHere
var XReapAgent = reapAgent
var XReapForPeer = reapForPeer
var XRemoveEmptyWorktreeHere = removeEmptyWorktreeHere
var XRenameHere = renameHere
var XRenameTarget = renameTarget
var XReportedState = reportedState
var XRequireOperatorForHost = requireOperatorForHost
var XResolveTarget = resolveTarget
var XReviewTarget = reviewTarget
var XRuleOnWrite = ruleOnWrite

type XScreenSize = screenSize

var XSeconds = seconds

type XSessionMail = sessionMail

var XSignerTestAction = signerTestAction
var XSigningViewOf = signingViewOf

type XTextPayload = textPayload

var XTextWriteOf = textWriteOf
var XUsesSessionStream = usesSessionStream
var XWaitHere = waitHere

var XWithHostFacts = withHostFacts
var XWriteForms = writeForms

type XWriteGate = writeGate

const PaneNeedInput = paneNeedInput
const PaneNeedPane = paneNeedPane

var AdoptAgent = adoptAgent
var AttachHeld = attachHeld
var CoversAgent = coversAgent
var GovernWrite = governWrite
var LiveWorktreeOwner = liveWorktreeOwner
var NotTheHuman = notTheHuman
var ReapCandidates = reapCandidates
var RefuseChained = refuseChained
var RequireOriginPeer = requireOriginPeer
var RequirePeer = requirePeer
var RestartPipes = restartPipes

type Accepted = accepted

func AtAgentHost[T any](ctx context.Context, state *server.DaemonState, key string, act agentHostActs[T]) (T, error) {
	return atAgentHost(ctx, state, key, act)
}

var XRefusalRuling = refusalRuling
var XLockedRuling = lockedRuling

type XShellCall = shellCall

// NewShellCall is a shell call of command, as the gate reads it from a harness's tool call.
func NewShellCall(command string) shellCall { return shellCall{command: command} }
