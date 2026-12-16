package herdr

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func (c *herdrCLI) JSON(args []string) (json.RawMessage, error) { return c.json(args) }

func (c *herdrCLI) StartAgent(args []string, agentArgs []string) error {
	return c.startAgent(args, agentArgs)
}

func (c *herdrCLI) Names() (map[types.PlacedHandle]string, error) { return c.names() }

var InputRetry = inputRetry
var NewHerdrCli = newHerdrCli
var CreateHerdrHud = createHerdrHud

const HerdrBlockedEvent = herdrBlockedEvent

var HerdrReply = herdrReply
var ParseNotificationAnswer = parseNotificationAnswer
var ParsePane = parse[herdrPane]
var ParseTab = parse[herdrTab]
var ParsePaneListReply = parse[paneListReply]
var ParseTabListReply = parse[tabListReply]
var ParseAgentListReply = parse[agentListReply]
var ParseProcessInfoReply = parse[processInfoReply]
var ParseTabOpenReply = parse[tabOpenReply]
var ParseMoveReply = parse[moveReply]
var ParsePaneOpenReply = parse[paneOpenReply]
var ParseLayoutReply = parse[layoutReply]
var ParseWorkspaceOpenReply = parse[workspaceOpenReply]
var ParseWorkspaceListReply = parse[workspaceListReply]
var ParseShownPanesReply = parse[shownPanesReply]

var CallerPaneHandle = callerPaneHandle
var DeliverHerdrNotification = deliverHerdrNotification
var HerdrEnvironmentPresent = herdrEnvironmentPresent
var InsideHerdr = insideHerdr
var IsNotificationShown = isNotificationShown
var ReadNotificationAnswer = readNotificationAnswer

const CustomStatusMax = customStatusMax

type HerdrCommandError = herdrCommandError

var CurrentCustomStatus = currentCustomStatus
var FindHerdrPane = findHerdrPane

type HerdrBackend = herdrBackend
type HerdrPane = herdrPane

var IsGoneHandleCode = isGoneHandleCode
var PaneName = paneName

// HasExecutor reports whether the HUD reaches herdr through a CLI with an executor.
func (h *HerdrHud) HasExecutor() bool { return h.cli.executor != nil }

// HasState reports whether the HUD holds its state.
func (h *HerdrHud) HasState() bool { return h.state != nil }

// Environment is the process environment the HUD reads.
func (h *HerdrHud) Environment() shared.PlexerEnv { return h.environment }

// LaunchArgs is the command line a launch runs.
func (b *herdrBackend) LaunchArgs(adapter types.AgentAdapter, opts types.BackendSpawnOpts) ([]string, error) {
	return b.launchArgs(adapter, opts)
}

// NewHerdrCommandError builds a herdr command failure with its code and message.
func NewHerdrCommandError(code orchd.Optional[string], message string) *herdrCommandError {
	return &herdrCommandError{Code: code, message: message}
}

var CreateHerdrCli = createHerdrCli
var NewHerdrBackendOnCli = newHerdrBackendOnCli
