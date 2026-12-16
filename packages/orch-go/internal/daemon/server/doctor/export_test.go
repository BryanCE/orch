package doctor

import orchsettings "github.com/BryanCE/orch/packages/orch-go/internal/settings"

// WithSettingsRegistry sets the unexported settings registry of a doctor context.
func WithSettingsRegistry(c DoctorContext, reg *orchsettings.Registry) DoctorContext {
	c.settingsRegistry = reg
	return c
}

type BindingDefinition = bindingDefinition
type BindingIdentity = bindingIdentity

var CheckBindingAnswers = checkBindingAnswers
var CheckBins = checkBins
var CheckDaemonSocket = checkDaemonSocket
var CheckDeadAgents = checkDeadAgents
var ExportCheckHarnessModels = checkHarnessModels
var ExportCheckModelsOfHarness = checkModelsOfHarness
var CheckMalformedPresenceRecords = checkMalformedPresenceRecords
var CheckNotifications = checkNotifications
var CheckOrchRelease = checkOrchRelease
var CheckProvenanceDepth = checkProvenanceDepth
var CheckServerAnswers = checkServerAnswers
var CheckSingleInstall = checkSingleInstall
var CheckStore = checkStore
var CheckUnclaimedAgents = checkUnclaimedAgents
var CheckUnrunnableTasks = checkUnrunnableTasks
var CheckUnscopedTasks = checkUnscopedTasks
var DeclaredStoreTables = declaredStoreTables

type DoctorAdapter = doctorAdapter

const DrizzleMigrationsTable = drizzleMigrationsTable
const GrantSigningID = grantSigningID
const GrantSigningLabel = grantSigningLabel

var GrantSigningResult = grantSigningResult
var HumanAge = humanAge
var Isolated = isolated
var OrchInstalls = orchInstalls
var ReadDoctorSettings = readDoctorSettings
var RunnerPlain = runnerPlain
var SettingsDependent = settingsDependent

// DoctorSettingsRead wraps the settings doctor read so a test can ask whether they are empty.
type DoctorSettingsRead doctorSettings

// None reports whether the read holds no settings, no project file and no enabled adapter or backend.
func (read DoctorSettingsRead) None() bool {
	return read.settings == nil && read.projectFile == nil && len(read.enabledAdapters) == 0 && len(read.enabledBackends) == 0 && !read.configuredBackend.Set
}

var BackendCapabilitiesVerdict = backendCapabilitiesVerdict
var BackendVersionsVerdict = backendVersionsVerdict
var CheckCommandLocks = checkCommandLocks
var CheckDaemonLock = checkDaemonLock
var CheckDaemonPresence = checkDaemonPresence
var CheckDaemonStaleness = checkDaemonStaleness
var CheckDeclaredVsReality = checkDeclaredVsReality
var CheckExtensionStaleness = checkExtensionStaleness
var CheckGrantSigning = checkGrantSigning
var CheckHelpDocs = checkHelpDocs
var CheckNotifiers = checkNotifiers
var CheckNotifySinks = checkNotifySinks
var CheckProjectSettings = checkProjectSettings
var CheckRuntime = checkRuntime
var CheckSkillLinks = checkSkillLinks
var CheckSpawnLimits = checkSpawnLimits
var CommandOutput = commandOutput
var IsDrvFsPath = isDrvFsPath
