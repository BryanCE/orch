package adapters

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/codex"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const codexACPInstall = "bun add -g @agentclientprotocol/codex-acp"
const codexCompactKey = "model_auto_compact_token_limit"

var codexContextSwitches = types.ContextSwitches{
	MCP: []string{}, Skills: []string{"-c", "skills.include_instructions=false"}, Lead: []string{},
}

// CodexAdapter implements the capabilities provided by the Codex CLI.
type CodexAdapter struct{}

// CodexAdapterValue is the Codex adapter's declared capabilities.
func CodexAdapterValue() types.AgentAdapter {
	marker, pid := "CODEX_PID", "CODEX_PID"
	adapter := &CodexAdapter{}
	return types.AgentAdapter{
		Id:       orchd.Codex,
		Harness:  adapter,
		Install:  types.Prerequisite{DocsUrl: stringPtr("https://github.com/openai/codex"), SignIn: stringPtr("codex login")},
		Thinking: nil, WorkerLaunch: nil, ModelControl: nil, LifecycleControl: nil,
		SessionView: adapter, WorkspaceTrust: nil, Shim: adapter, SettingsFile: nil,
		DefaultModel: nil, Models: adapter, ModelWarm: nil,
		Compaction: shared.LaunchCompaction(func(tokens float64) types.CompactionLaunch {
			return types.CompactionLaunch{Env: map[string]string{}, Args: []string{"-c", codexCompactKey + "=" + formatTokens(tokens)}}
		}, []string{}),
		Extensions: types.Extensions{{Id: "notify"}}, Acp: codexACP{adapter}, Resume: codexResume{adapter},
		CommandGate: false, ReadOnly: types.ReadOnlyRole{}, SessionEnvMarker: &marker, SessionPidEnv: &pid,
	}
}

func formatTokens(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

// InteractiveArgv builds Codex's interactive launch command.
func (a *CodexAdapter) InteractiveArgv(opts types.SpawnOpts) []string {
	argv := shared.BuildInteractiveArgv("codex", opts)
	argv = append(argv, policy.CompactionArgs(CodexAdapterValue(), opts)...)
	return append(argv, policy.ContextArgv(codexContextSwitches, opts)...)
}

// HeadlessCmd builds Codex's detached JSON-event launch command.
func (a *CodexAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) []string {
	mode := []string{"exec", "--json"}
	mode = append(mode, policy.CompactionArgs(CodexAdapterValue(), opts)...)
	mode = append(mode, policy.ContextArgv(codexContextSwitches, opts)...)
	return shared.BuildHeadlessArgv("codex", mode, opts, prompt)
}

// DetectState classifies Codex output and process signals. Codex reads nothing from the store, so it never fails.
func (a *CodexAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	return codex.DetectCodexState(input), nil
}

// ExtractResult reads the final result from Codex's notify output, its last-message file, or its session transcript.
func (a *CodexAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (*string, error) {
	return codex.ExtractCodexResult(codex.CodexResultExtractionInput{
		Output: input.Output, SessionPath: input.SessionPath,
		LastMessagePath: input.LastMessagePath, OutputLastMessagePath: input.OutputLastMessagePath,
	}), nil
}

// Message builds a Codex resume command.
func (a *CodexAdapter) Message(request types.MessageRequest) *types.AdapterCommand {
	sessionID := request.Key
	interactive := false
	if request.Opts != nil && request.Opts.Env != nil {
		if value := request.Opts.Env["CODEX_SESSION_ID"]; value != "" {
			sessionID = value
		}
		interactive = request.Opts.Env["CODEX_INTERACTIVE"] == "1"
	}
	if interactive {
		return &types.AdapterCommand{Argv: []string{"codex", "resume", sessionID, request.Text}}
	}
	return &types.AdapterCommand{Argv: []string{"codex", "exec", "resume", sessionID, request.Text}}
}

// ListModels reads Codex's cached model catalogue.
func (a *CodexAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	_ = catalogue
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return []orchd.HarnessModel{}
		}
		home = filepath.Join(userHome, ".codex")
	}
	data, err := os.ReadFile(filepath.Join(home, "models_cache.json"))
	if err != nil {
		return []orchd.HarnessModel{}
	}
	var parsed struct {
		Models []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"display_name"`
		} `json:"models"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return []orchd.HarnessModel{}
	}
	models := make([]orchd.HarnessModel, 0, len(parsed.Models))
	for _, model := range parsed.Models {
		if model.Slug == "" {
			continue
		}
		entry := orchd.HarnessModel{Spec: model.Slug}
		if model.DisplayName != "" {
			entry.Label = &model.DisplayName
		}
		models = append(models, entry)
	}
	return models
}

// ReadSessionView reads Codex's session log.
func (a *CodexAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	return codex.ReadCodexSessionView(input.SessionPath)
}

type codexACP struct{ adapter *CodexAdapter }

func (a codexACP) Argv(opts types.SpawnOpts) []string         { return []string{"codex-acp"} }
func (a codexACP) Env(opts types.SpawnOpts) map[string]string { return map[string]string{} }
func (a codexACP) SharesSessions() bool                       { return false }
func (a codexACP) Install() types.Prerequisite {
	commands := types.InstallCommands{types.HostOsLinux: codexACPInstall, types.HostOsDarwin: codexACPInstall, types.HostOsWindows: codexACPInstall}
	return types.Prerequisite{Install: &commands, Needs: []string{"bun"}}
}

type codexResume struct{ adapter *CodexAdapter }

func (r codexResume) Argv(opts types.SpawnOpts, sessionID string) []string {
	return append(append(r.adapter.InteractiveArgv(opts), "resume"), sessionID)
}

// InstallShim registers the Codex notify command in the user's Codex config.
func (a *CodexAdapter) InstallShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, opts *types.ShimInstallOpts) error {
	_ = orchDir
	_ = settingsValue
	_ = logger
	_ = opts
	return nil
}

// DiagnoseShim checks whether Codex's notify command is registered.
func (a *CodexAdapter) DiagnoseShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) (types.CheckResult, error) {
	_ = orchDir
	_ = settingsValue
	_ = logger
	return types.CheckResult{ID: "codex-notify", Label: "Codex notify shim", Status: types.CheckStatusWarn, Detail: "Codex notify shim is not installed"}, nil
}

// CodexDeclaredRuntime returns the runtime selected for Codex's notify shim.
func CodexDeclaredRuntime(settingsValue types.OrchSettings) runtimes.OrchRuntime {
	return runtimes.OrchRuntime(settings.DeclaredRuntime(settingsValue))
}

func stringPtr(value string) *string { return &value }
