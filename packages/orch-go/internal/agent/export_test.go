package agent

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func NewCompactionSettings(settings types.SettingsManager) compactionSettings {
	return compactionSettings{settings: settings}
}

func NewCompactionHarness(harness types.HarnessApi) compactionHarness {
	return compactionHarness{harness: harness}
}

var ToolNames = toolNames
var DriveStateFrom = driveStateFrom
var HashExtensionFile = hashExtensionFile

func NewCompactionContext(ctx types.HarnessContext) compactionContext {
	return compactionContext{ctx: ctx}
}

var ResolveRegistryModel = resolveRegistryModel

type ResolvedModel = resolvedModel

var ResolveRegistryModelJSON = resolveRegistryModelJSON

type ThinkingLevel = thinkingLevel

var CreateModelControl = createModelControl
var RegisterPeerTools = registerPeerTools
var ResolvePeer = resolvePeer

const Last_text_max = last_text_max

var ParseSessionLog = parseSessionLog

type RecipientStatus = recipientStatus

var ExtractText = extractText
var FormatPeerLines = formatPeerLines
var IsAssistantMessageLike = isAssistantMessageLike
var ReadAgentResult = readAgentResult
var ReadAgentTail = readAgentTail
var RecipientFromStatus = recipientFromStatus
var RecipientLabel = recipientLabel
var RegisterCompaction = registerCompaction
var ToolResult = toolResult

func (c compactionContext) Tokens() orchd.Optional[float64] { return c.tokens() }

func (s compactionSettings) CompactAtTokens(agentID types.AgentId, model string) orchd.Optional[float64] {
	return s.compactAtTokens(agentID, model)
}

// toolNames is the names of the tools a harness holds, in no order.
func toolNames(tools map[string]types.HarnessTool) []string {
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	return names
}

type PresenceOptions = presenceOptions
type AgentPresence = agentPresence
type BridgeAnswer = bridgeAnswer

var CreateAgentPresence = createAgentPresence
var RegisterAgentTools = registerAgentTools

// NewPresenceOptions is the presence options a test gives: the identity, the daemon and the logger.
func NewPresenceOptions(identity types.HarnessIdentity, daemon types.DaemonLink, logger types.Logger) presenceOptions {
	return presenceOptions{Identity: identity, daemon: daemon, logger: logger}
}

func (p *agentPresence) SettleAnswer(deliveryID types.DeliveryId, questionID types.QuestionId, answer string) bool {
	return p.settleAnswer(deliveryID, questionID, answer)
}

func NewHarnessBridge(presence *agentPresence, worker bool) harnessBridge {
	return harnessBridge{presence: presence, worker: worker}
}

func (b harnessBridge) OwnKey() *string {
	return b.ownKey()
}

func AnswerResult(answer bridgeAnswer) json.RawMessage {
	return answer.result
}

func AnswerRefused(answer bridgeAnswer) orchd.Optional[orchd.ErrorCode] {
	return answer.refused
}

// DaemonLinkFixture is the parts of a daemon link a test replaces. The rest is what CreateDaemonLink makes.
type DaemonLinkFixture struct {
	Settings    types.SettingsManager
	Logger      types.Logger
	Connection  client.JsonLineLink
	Lines       chan wire.Line
	WaitRetry   func(context.Context, int64) error
	Endpoints   func() []client.Endpoint
	OpenLink    func(context.Context, client.Endpoint, client.LineHandlers) (client.JsonLineLink, error)
	LaunchClaim *json.RawMessage
}

func NewDaemonLinkFixture(fixture DaemonLinkFixture) *daemonLink {
	link := CreateDaemonLink("", fixture.Settings, fixture.Logger, func(string) string { return "" }, func() []string { return nil })
	link.link = fixture.Connection
	link.lines = fixture.Lines
	link.waitRetry = fixture.WaitRetry
	link.endpoints = fixture.Endpoints
	link.openLink = fixture.OpenLink
	link.launchClaim = fixture.LaunchClaim
	return link
}

func (d *daemonLink) ReadLines() {
	d.readLines(d.closeCh)
}

func (d *daemonLink) RequestOnLink(ctx context.Context, method string, params json.RawMessage) (BridgeAnswer, error) {
	return d.requestOnLink(ctx, method, params)
}

func (d *daemonLink) Disconnected() {
	d.disconnected()
}

func (d *daemonLink) PendingCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.pending)
}

func (d *daemonLink) AddPending(id int64, result chan BridgeAnswer) {
	d.pending[id] = pendingBridgeRequest{result: result}
}
