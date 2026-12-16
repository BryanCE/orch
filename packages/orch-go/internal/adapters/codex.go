package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/codex"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const codexACPInstall = "bun add -g @agentclientprotocol/codex-acp"
const codexCompactKey = "model_auto_compact_token_limit"

// contextSwitches are codex's flags that keep skills out of a worker.
func (a *codexAdapter) contextSwitches() types.ContextSwitches {
	return types.ContextSwitches{
		MCP: []string{}, Skills: []string{"-c", "skills.include_instructions=false"}, Lead: []string{},
	}
}

// codexHome is codex's config folder; CODEX_HOME moves it.
func codexHome(getenv func(string) string) string {
	return util.ToolDir(getenv, "CODEX_HOME", ".codex")
}

// codexConfigPath is the config file codex reads its notify command from.
func codexConfigPath(getenv func(string) string) string {
	return filepath.Join(codexHome(getenv), "config.toml")
}

// reportKeptNotify says why an edit leaves codex's config as it is, and reports whether it did.
func reportKeptNotify(out io.Writer, logger types.Logger, configPath string, edit codexNotifyEdit) (bool, error) {
	var err error
	switch edit.Status {
	case "ambiguous":
		logger.Warn("codex.notify-config-ambiguous", orchlog.Text("path", configPath))
		_, err = fmt.Fprintf(out, "  warning: could not read the top-level notify key in %s; Codex notify not changed\n", configPath)
	case "foreign":
		logger.Warn("codex.notify-foreign", orchlog.Text("path", configPath), orchlog.Text("value", edit.ForeignValue))
		_, err = fmt.Fprintf(out, "  warning: %s already has a non-orch notify program (%s); leaving it - codex notify presence is disabled (headless session-tail parsing still works)\n", configPath, edit.ForeignValue)
	case "unchanged":
		_, err = fmt.Fprintf(out, "Codex notify: already configured in %s\n", configPath)
	default:
		return false, nil
	}
	return true, err
}

// installCodexNotifyShim wires the orch notify command into the top-level notify key of codex's config.toml.
// It covers orch setup and any codex session not launched through orch's own argv, and never overwrites a foreign value.
func installCodexNotifyShim(getenv func(string) string, out io.Writer, logger types.Logger) error {
	shim, err := util.Sibling(util.BinaryCodexNotify)
	if err != nil {
		return err
	}
	argv, err := codexNotifyArgv()
	if err != nil {
		return err
	}
	configPath := codexConfigPath(getenv)
	raw, err := os.ReadFile(configPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		logger.Warn("codex.notify-config-read-failed", orchlog.Text("path", configPath), orchlog.Text("error", err.Error()))
		_, err = fmt.Fprintf(out, "  warning: could not read %s; Codex notify not changed (%s)\n", configPath, err.Error())
		return err
	}
	edit := editCodexNotifyConfig(string(raw), argv)
	if reported, err := reportKeptNotify(out, logger, configPath, edit); reported || err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0o777); err != nil {
		return err
	}
	if err := os.WriteFile(configPath, []byte(edit.Text), 0o666); err != nil {
		return err
	}
	change := "updated"
	if edit.Status == "inserted" {
		change = "added"
	}
	if _, err := fmt.Fprintf(out, "Codex notify: %s in %s\n", change, configPath); err != nil {
		return err
	}
	if _, err := os.Stat(shim); err != nil {
		return warnMissingFromInstall(out, logger, "codex.shim-missing", shim)
	}
	return nil
}

var codexNotifyKeyLine = regexp.MustCompile(`^[` + js.SpaceClass + `]*notify[` + js.SpaceClass + `]*=`)

// diagnoseCodexNotifyShim verifies the top-level notify key installCodexNotifyShim writes. reinstall repairs it.
func diagnoseCodexNotifyShim(getenv func(string) string, reinstall func() error) (types.CheckResult, error) {
	warn := func(detail string) types.CheckResult {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "codex-notify", Label: "Codex notify shim", Status: types.CheckStatusWarn, Detail: detail}}
	}
	warnRepairable := func(detail string) types.CheckResult {
		result := warn(detail)
		result.Apply = reinstall
		result.Fix = &orchd.CheckFix{Description: "register orch's codex notify shim"}
		return result
	}
	configPath := codexConfigPath(getenv)
	shim, err := util.Sibling(util.BinaryCodexNotify)
	if err != nil {
		return types.CheckResult{}, err
	}
	if _, err := os.Stat(shim); err != nil {
		command, err := reinstallCommand()
		if err != nil {
			return types.CheckResult{}, err
		}
		return warn(shim + " is missing from the install; fix: " + command), nil
	}
	raw, err := os.ReadFile(configPath)
	if errors.Is(err, os.ErrNotExist) {
		return warnRepairable("missing " + configPath), nil
	}
	if err != nil {
		return warn("could not read " + configPath), nil
	}
	line := ""
	for _, entry := range codexConfigLineBreak.Split(string(raw), -1) {
		if codexNotifyKeyLine.MatchString(entry) {
			line = entry
			break
		}
	}
	if line == "" {
		return warnRepairable("missing notify in " + configPath), nil
	}
	if !strings.Contains(line, "codex-notify") {
		return warn("foreign notify in " + configPath + "; orch notify is disabled"), nil
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "codex-notify", Label: "Codex notify shim", Status: types.CheckStatusOk, Detail: "Codex notify shim is current (" + shim + ")"}}, nil
}

// codexAdapter implements the capabilities provided by the Codex CLI.
type codexAdapter struct{}

// codexAdapterValue is the Codex adapter's declared capabilities.
func codexAdapterValue() types.AgentAdapter {
	marker, pid := "CODEX_PID", "CODEX_PID"
	adapter := &codexAdapter{}
	return types.AgentAdapter{
		Id:          orchd.Codex,
		Harness:     adapter,
		Install:     types.Prerequisite{DocsUrl: orchd.Some("https://github.com/openai/codex"), SignIn: orchd.Some("codex login")},
		SessionView: adapter, Shim: adapter, Models: adapter,
		Compaction: shared.LaunchCompaction(func(tokens float64) types.CompactionLaunch {
			return types.CompactionLaunch{Env: map[string]string{}, Args: []string{"-c", codexCompactKey + "=" + strconv.FormatFloat(tokens, 'f', -1, 64)}}
		}, []string{}),
		Extensions: types.Extensions{{Id: "notify"}}, Acp: codexACP{adapter}, Resume: codexResume{adapter},
		SessionEnvMarker: orchd.Some(marker), SessionPidEnv: orchd.Some(pid),
	}
}

// InteractiveArgv builds Codex's interactive launch command.
func (a *codexAdapter) InteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	argv := shared.BuildInteractiveArgv("codex", opts)
	argv = append(argv, policy.CompactionArgs(codexAdapterValue(), opts)...)
	return append(argv, policy.ContextArgv(a.contextSwitches(), opts)...), nil
}

// HeadlessCmd builds Codex's detached JSON-event launch command.
func (a *codexAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	mode := []string{"exec", "--json"}
	mode = append(mode, policy.CompactionArgs(codexAdapterValue(), opts)...)
	mode = append(mode, policy.ContextArgv(a.contextSwitches(), opts)...)
	return shared.BuildHeadlessArgv("codex", mode, opts, prompt), nil
}

// DetectState classifies Codex output and process signals. Codex reads nothing from the store, so it never fails.
func (a *codexAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	return codex.DetectCodexState(input), nil
}

// ExtractResult reads the final result from Codex's notify output, its last-message file, or its session transcript.
func (a *codexAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (orchd.Optional[string], error) {
	return codex.ExtractCodexResult(codex.CodexResultExtractionInput{
		Output: input.Output, SessionPath: input.SessionPath,
		LastMessagePath: input.LastMessagePath, OutputLastMessagePath: input.OutputLastMessagePath,
	}), nil
}

// Message builds a Codex resume command.
func (a *codexAdapter) Message(request types.MessageRequest) *types.AdapterCommand {
	sessionID := request.Key
	interactive := false
	if request.Opts != nil && request.Opts.Env != nil {
		if value, set := request.Opts.Env["CODEX_SESSION_ID"]; set {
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
func (a *codexAdapter) ListModels(_ types.ModelCatalogue) []orchd.HarnessModel {
	data, err := os.ReadFile(filepath.Join(codexHome(os.Getenv), "models_cache.json"))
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
			entry.Label = model.DisplayName
		}
		models = append(models, entry)
	}
	return models
}

// ReadSessionView reads Codex's session log.
func (a *codexAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	return codex.ReadCodexSessionView(input.SessionPath)
}

type codexACP struct{ adapter *codexAdapter }

func (a codexACP) Argv(opts types.SpawnOpts) []string         { return []string{"codex-acp"} }
func (a codexACP) Env(opts types.SpawnOpts) map[string]string { return map[string]string{} }
func (a codexACP) SharesSessions() bool                       { return false }
func (a codexACP) Install() types.Prerequisite {
	commands := types.InstallCommands{types.HostOsLinux: codexACPInstall, types.HostOsDarwin: codexACPInstall, types.HostOsWindows: codexACPInstall}
	return types.Prerequisite{Install: &commands, Needs: []string{"bun"}}
}

type codexResume struct{ adapter *codexAdapter }

func (r codexResume) Argv(opts types.SpawnOpts, sessionID types.SessionId) ([]string, error) {
	argv, err := r.adapter.InteractiveArgv(opts)
	if err != nil {
		return nil, err
	}
	return append(append(argv, "resume"), string(sessionID)), nil
}

// InstallShim registers the orch notify command as codex's completion writer.
func (a *codexAdapter) InstallShim(_ types.OrchDir, _ types.OrchSettings, logger types.Logger, _ *types.ShimInstallOpts) error {
	return installCodexNotifyShim(os.Getenv, os.Stdout, logger)
}

// DiagnoseShim verifies the top-level notify key InstallShim writes. Repairing it is reinstalling it: InstallShim is idempotent.
func (a *codexAdapter) DiagnoseShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) (types.CheckResult, error) {
	return diagnoseCodexNotifyShim(os.Getenv, func() error { return a.InstallShim(orchDir, settingsValue, logger, nil) })
}
