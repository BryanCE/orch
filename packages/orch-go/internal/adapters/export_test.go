package adapters

import (
	"context"
	"encoding/json"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var XbridgeModelArgv = bridgeModelArgv

const XclaudeBin = claudeBin

var XclaudeHookMatcher = claudeHookMatcher
var XclaudeMarketplaceDir = claudeMarketplaceDir
var XclaudeMarketplaceFile = claudeMarketplaceFile

const XclaudeMarketplaceText = claudeMarketplaceText

var XclaudeModBundlePath = claudeModBundlePath

const XclaudeModFile = claudeModFile

var XclaudePluginDir = claudePluginDir
var XclaudePluginFiles = claudePluginFiles

const XclaudePluginID = claudePluginID

var XclaudeRefusal = claudeRefusal
var XclaudeSettingsPath = claudeSettingsPath
var XclaudeUserSettingsPath = claudeUserSettingsPath
var XclaudeWorkerSettingsPath = claudeWorkerSettingsPath

type XcodexAdapter = codexAdapter

func XdataRecord[T any](response json.RawMessage, what string) (T, error) {
	return dataRecord[T](response, what)
}
func XdecodeLoose[T any](raw []byte) (T, error) { return decodeLoose[T](raw) }

var XdiagnoseCodexNotifyShim = diagnoseCodexNotifyShim
var XdiagnoseExtensionLink = diagnoseExtensionLink
var XdriveSession = driveSession
var XeachClaudeHookEvent = eachClaudeHookEvent

type XenvironmentBody = environmentBody

var XinstallCodexNotifyShim = installCodexNotifyShim
var XinstallExtensionLink = installExtensionLink
var XinstalledBinaryVersion = installedBinaryVersion

type XmodelBody = modelBody
type XmodelRef = modelRef

var XnewOpencodeServerOwner = newOpencodeServerOwner

const XompExtension = ompExtension

var XopenSessionOn = openSessionOn

type XopencodeAdapter = opencodeAdapter
type XopencodeResume = opencodeResume

var XparseOmpModelsOutput = parseOmpModelsOutput
var XparsePiModelsOutput = parsePiModelsOutput

const XpiExtension = piExtension

var XpublishSnapshot = publishSnapshot
var XreportedRefusal = reportedRefusal

type XrequestBody = requestBody
type XserverEvent = serverEvent

type XserverListener = serverListener
type XsessionCreateBody = sessionCreateBody
type XsessionLaunch = sessionLaunch
type XsessionLocation = sessionLocation

var XsettingsDefaultModel = settingsDefaultModel
var XsettingsText = settingsText
var XtoolPolicyArgv = toolPolicyArgv

type XvalidateReport = validateReport

var XwithConnectorSwitch = withConnectorSwitch
var XwithLeadPlugin = withLeadPlugin
var XwithWorkerPlugin = withWorkerPlugin
var XwriteTrustEntry = writeTrustEntry
var XwriteWorkerSettings = writeWorkerSettings

var AllAdapters = allAdapters
var BlockText = blockText
var ClaudeHookCommand = claudeHookCommand
var ClaudeHooksSettingsPath = claudeHooksSettingsPath
var CodexNotifyArgv = codexNotifyArgv
var EditCodexNotifyConfig = editCodexNotifyConfig
var ExtensionBundlePath = extensionBundlePath
var IsToolCallContentBlock = isToolCallContentBlock
var NewClaudeAdapter = newClaudeAdapter
var NewOmpAdapter = newOmpAdapter
var NewPiAdapter = newPiAdapter
var ParseSession = parseSession

func (a *ompAdapter) Declared() types.AgentAdapter    { return a.declared() }
func (a *piAdapter) Declared() types.AgentAdapter     { return a.declared() }
func (a *claudeAdapter) Declared() types.AgentAdapter { return a.declared() }

type XcatalogueQuery = catalogueQuery
type XcodexACP = codexACP
var XlaunchOf = launchOf
type XmodelCatalogue = modelCatalogue
type XopencodeConnection = opencodeConnection
type XopencodeServer = opencodeServer

var XlendServer = lendServer
var XopencodeServerDriver = opencodeServerDriver
type XopencodeTerminalSession = opencodeTerminalSession
const XpasswordEnv = passwordEnv
type XrunningOpencodeServer = runningOpencodeServer
var XserverIdentity = serverIdentity
var XsessionOpenCwd = sessionOpenCwd
var XterminalArgv = terminalArgv

// NewCodexACP builds the Codex ACP launcher of one adapter.
func NewCodexACP(adapter *codexAdapter) codexACP { return codexACP{adapter} }

// WithCatalogueSleep returns deps with the retry pause replaced.
func WithCatalogueSleep(deps CatalogueDependencies, sleep func(context.Context, time.Duration) error) CatalogueDependencies {
	deps.sleep = sleep
	return deps
}

func (c *modelCatalogue) Query(bin string, argv []string, stdin orchd.Optional[string]) catalogueQuery {
	return c.query(bin, argv, stdin)
}

func (c *modelCatalogue) Execute(ctx context.Context, query catalogueQuery) (string, error) {
	return c.execute(ctx, query)
}

func (c *modelCatalogue) Retry(ctx context.Context, query catalogueQuery) (string, error) {
	return c.retry(ctx, query)
}

// NewOpencodeConnection builds a shared-server connection around server.
func NewOpencodeConnection(server opencodeServer, release func()) opencodeConnection {
	return opencodeConnection{server: server, release: release}
}

// NewOpencodeTerminalSession builds the terminal session of one agent on server.
func NewOpencodeTerminalSession(server opencodeServer, release func(), sessionID types.SessionId, cwd string) opencodeTerminalSession {
	return opencodeTerminalSession{server: server, release: release, sessionID: sessionID, cwd: cwd}
}

func (s opencodeTerminalSession) SessionID() types.SessionId { return s.sessionId() }

// NewRunningOpencodeServer builds a server record at url that has no listeners yet.
func NewRunningOpencodeServer(url, authorization string, reconnect time.Duration) *runningOpencodeServer {
	return &runningOpencodeServer{url: url, authorization: authorization, exited: make(chan struct{}), listeners: make(map[serverListener]struct{}), reconnect: reconnect}
}

