package client

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type DaemonProbe = daemonProbe
type DaemonSilence = daemonSilence

var DialTimeout = dialTimeout
var IsNotListening = isNotListening
var LastDaemonEvent = lastDaemonEvent
var NewDaemonAbsentError = newDaemonAbsentError
var NewDaemonUnreachableError = newDaemonUnreachableError
var ReadPortPath = readPortPath
var ReceiveResponse = receiveResponse

type RequestAnswer = requestAnswer

// RequestOutcome exposes requestOutcome, which is generic and so cannot be a var.
func RequestOutcome[R any](ctx context.Context, orchDir types.OrchDir, call wire.Call[R], timeoutMs int64) (RequestAnswer, error) {
	return requestOutcome(ctx, orchDir, call, timeoutMs)
}

var AnsweredResult = answeredResult

type RequestAnswered = requestAnswered
type RequestRefused = requestRefused
type RequestUnreachable = requestUnreachable

var ScanLines = scanLines
var DecodeScan = decodeScan
