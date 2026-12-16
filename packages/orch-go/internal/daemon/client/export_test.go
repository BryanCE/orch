package client

import (
	"context"
	"net"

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

// RequestAnswer holds the answer requestOutcome returned.
type RequestAnswer struct{ Held requestAnswer }

// RequestOutcome exposes requestOutcome, which is generic and so cannot be a var.
func RequestOutcome[R any](ctx context.Context, orchDir types.OrchDir, call wire.Call[R], timeoutMs int64) (RequestAnswer, error) {
	held, err := requestOutcome(ctx, orchDir, call, timeoutMs)
	return RequestAnswer{Held: held}, err
}

var AnsweredResult = answeredResult

type RequestAnswered = requestAnswered
type RequestRefused = requestRefused
type RequestUnreachable = requestUnreachable

var ScanLines = scanLines
var DecodeScan = decodeScan

const DaemonProbeNotListening = daemonProbeNotListening
const DaemonSilenceStageConnect = daemonSilenceStageConnect
const DaemonSilenceStageResponse = daemonSilenceStageResponse
const PresenceSessionKindNotOrch = presenceSessionKindNotOrch

var DaemonEnv = daemonEnv
var DaemonOwnershipFiles = daemonOwnershipFiles
var LineResponse = lineResponse
var ReadPortFile = readPortFile
var WriteEncodedLine = writeEncodedLine

// SetDial sets the dial of options, for the external test.
func SetDial(v *ServeOptions, x func(context.Context) (net.Conn, error)) { v.dial = x }

// Valid forwards to valid for the external test.
func (v daemonProbe) Valid() bool { return v.valid() }

// LastSeq forwards to lastPassedSeq for the external test.
func (s *Subscription) LastSeq() int64 { return s.lastPassedSeq() }
