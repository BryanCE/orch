package adapters

import (
	"encoding/json"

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
var XopencodeServerDriver = opencodeServerDriver
type XopencodeTerminalSession = opencodeTerminalSession
const XpasswordEnv = passwordEnv
type XrunningOpencodeServer = runningOpencodeServer
var XserverIdentity = serverIdentity
var XsessionOpenCwd = sessionOpenCwd
var XterminalArgv = terminalArgv
