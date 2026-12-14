package adapters

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	ompext "github.com/BryanCE/orch/packages/orch-go/internal/extensions/omp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const ompExtension types.ExtensionName = "omp-bridge"

var ompModelsArgv = []string{"models", "--json"}
var ompContextSwitches = types.ContextSwitches{MCP: []string{}, Skills: []string{"--no-skills"}, Lead: []string{}}

// ompAgentDir is omp's config root, read at call time so a redirected HOME is honoured.
func ompAgentDir(getenv func(string) string) string {
	return filepath.Join(shared.HomeDir(getenv), ".omp", "agent")
}

// parseOmpModelsOutput maps omp's provider/id output onto orch's model vocabulary.
func parseOmpModelsOutput(stdout string) []orchd.HarnessModel {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil || payload == nil {
		return []orchd.HarnessModel{}
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(payload["models"], &rows); err != nil {
		return []orchd.HarnessModel{}
	}
	models := make([]orchd.HarnessModel, 0, len(rows))
	for _, row := range rows {
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(row, &entry); err != nil || entry == nil {
			continue
		}
		provider, providerOK := jsonString(entry["provider"])
		id, idOK := jsonString(entry["id"])
		if !providerOK || !idOK || provider == "" || id == "" {
			continue
		}
		model := orchd.HarnessModel{Spec: provider + "/" + id}
		if name, ok := jsonString(entry["name"]); ok && name != "" {
			model.Label = &name
		}
		models = append(models, model)
	}
	return models
}

func jsonString(value json.RawMessage) (string, bool) {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return "", false
	}
	return text, true
}

// ompToolArgv gives the tool-gating flags for one worker.
func ompToolArgv(opts types.SpawnOpts) []string {
	return toolPolicyArgv("--no-tools", opts.Workers, opts.Tools)
}

// OmpAdapter is omp (@oh-my-pi/pi-coding-agent), driven through orch's omp-bridge extension.
type OmpAdapter struct {
	PiBridgeAdapter
	packageRoot string
}

// NewOmpAdapter builds omp's adapter. packageRoot is the installed orch package, which ships the bridge bundle.
// db is the store the adapter reads presence from.
func NewOmpAdapter(packageRoot string, db *store.Store) *OmpAdapter {
	adapter := &OmpAdapter{packageRoot: packageRoot}
	adapter.PiBridgeAdapter = PiBridgeAdapter{resumeFlag: "--resume", harness: adapter, db: db}
	return adapter
}

// Declared is omp's capabilities as the adapter registry reads them; each role is this adapter.
func (a *OmpAdapter) Declared() types.AgentAdapter {
	install := "bun add -g @oh-my-pi/pi-coding-agent"
	installCommands := types.InstallCommands{types.HostOsLinux: install, types.HostOsDarwin: install, types.HostOsWindows: install}
	var marker, sessionID *string
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == string(orchd.Omp) {
			marker, sessionID = env.Marker, env.SessionID
			break
		}
	}
	return types.AgentAdapter{
		Id: orchd.Omp, Harness: a, Install: types.Prerequisite{Install: &installCommands, Needs: []string{"bun"}, SignIn: stringPtr("omp setup")},
		WorkerLaunch: a, ModelControl: a, LifecycleControl: a, SessionView: a, Shim: a, DefaultModel: a, Models: a, ModelWarm: a, Resume: a,
		ReadOnly: types.ReadOnlyRole{Tools: ompext.OmpTools}, SessionEnvMarker: marker, SessionIdEnv: sessionID,
	}
}

// InteractiveArgv starts omp directly in an interactive backend session.
func (a *OmpAdapter) InteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	return append([]string{"omp"}, bridgeModelArgv(opts)...), nil
}

// RestrictedInteractiveArgv starts omp as an orch worker under its tool and context policy.
func (a *OmpAdapter) RestrictedInteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	argv := []string{"omp"}
	argv = append(argv, ompToolArgv(opts)...)
	argv = append(argv, policy.ContextArgv(ompContextSwitches, opts)...)
	return append(argv, bridgeModelArgv(opts)...), nil
}

// HeadlessCmd starts omp with the initial prompt for headless runs.
func (a *OmpAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	argv := append([]string{"omp"}, bridgeModelArgv(opts)...)
	return append(argv, prompt), nil
}

// RestrictedHeadlessCmd starts omp headless under the worker policy.
func (a *OmpAdapter) RestrictedHeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	argv := []string{"omp"}
	argv = append(argv, ompToolArgv(opts)...)
	argv = append(argv, policy.ContextArgv(ompContextSwitches, opts)...)
	argv = append(argv, bridgeModelArgv(opts)...)
	return append(argv, prompt), nil
}

// DiagnoseShim verifies the extension link and bundle written by InstallShim.
func (a *OmpAdapter) DiagnoseShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger) (types.CheckResult, error) {
	return DiagnoseExtensionLink(a.packageRoot, string(orchd.Omp), filepath.Join(ompAgentDir(os.Getenv), "extensions"), ompExtension)
}

// DefaultModelString reads omp's persisted default model from its agent folder's settings.json.
func (a *OmpAdapter) DefaultModelString() *string {
	return settingsDefaultModel(ompAgentDir(os.Getenv))
}

// InstallShim links the prebuilt omp-bridge bundle into omp's extension directory.
func (a *OmpAdapter) InstallShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger, opts *types.ShimInstallOpts) error {
	return InstallExtensionLink(a.packageRoot, string(orchd.Omp), filepath.Join(ompAgentDir(os.Getenv), "extensions"), ompExtension, opts)
}

// ListModels reads omp's model list through the catalogue.
func (a *OmpAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	return parseOmpModelsOutput(catalogue.Read(string(orchd.Omp), ompModelsArgv, nil))
}

// WarmModels starts a background query of omp's model list.
func (a *OmpAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return catalogue.Warm(ctx, string(orchd.Omp), ompModelsArgv, nil)
}
