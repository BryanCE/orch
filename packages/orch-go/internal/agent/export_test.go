package agent

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
