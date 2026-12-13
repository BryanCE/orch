package adapters

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The OpenCode installer supports the same platforms as other POSIX installers.
const opencodeInstallCommand = "curl -fsSL https://opencode.ai/v2/install | bash"

// OpencodeModelsArgv asks opencode to list its models.
var OpencodeModelsArgv = []string{"models"}

var opencodeModelLine = regexp.MustCompile(`^[\w.-]+/\S+$`)

// OpencodeAdapter implements the capabilities provided by OpenCode.
type OpencodeAdapter struct{ StateFallback bool }

// OpencodeAdapterValue is the OpenCode adapter's declared capabilities.
func OpencodeAdapterValue() types.AgentAdapter {
	marker, sessionID := opencodeSessionVariables()
	form := types.FormId("server")
	return types.AgentAdapter{
		Id:      orchd.Opencode,
		Harness: &OpencodeAdapter{StateFallback: true},
		Install: types.Prerequisite{
			Install: &types.InstallCommands{types.HostOsLinux: opencodeInstallCommand, types.HostOsDarwin: opencodeInstallCommand, types.HostOsWindows: "npm i -g @opencode/cli"},
			DocsUrl: stringPointer("https://opencode.ai/docs/"),
			SignIn:  stringPointer("opencode auth login"),
		},
		PreferredForm:    &form,
		SkillsDir:        nil,
		Models:           &opencodeModels{adapter: &OpencodeAdapter{StateFallback: true}},
		ModelWarm:        &opencodeModels{adapter: &OpencodeAdapter{StateFallback: true}},
		LifecycleControl: opencodeLifecycle{},
		Extensions:       types.Extensions{{Id: "native"}},
		Acp:              opencodeACP{},
		Server:           OpencodeServerDriver(),
		Resume:           opencodeResume{},
		CommandGate:      false,
		ReadOnly:         types.ReadOnlyRole{},
		SessionEnvMarker: marker,
		SessionIdEnv:     sessionID,
	}
}

func opencodeSessionVariables() (*string, *string) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == "opencode" {
			return env.Marker, env.SessionID
		}
	}
	return nil, nil
}

// InteractiveArgv builds OpenCode's terminal program launch.
func (a *OpencodeAdapter) InteractiveArgv(opts types.SpawnOpts) []string { return []string{"opencode"} }

// HeadlessCmd builds OpenCode's detached JSON-event launch command.
func (a *OpencodeAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) []string {
	return shared.BuildHeadlessArgv("opencode", []string{"run", "--format", "json"}, opts, prompt)
}

// DetectState classifies OpenCode process output and its exit status.
func (a *OpencodeAdapter) DetectState(_ context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	if input.Signal != nil && *input.Signal != "" || input.ExitCode != nil && *input.ExitCode != 0 {
		return orchd.AgentStateError, nil
	}
	if input.ExitCode != nil && *input.ExitCode == 0 {
		return orchd.AgentStateDone, nil
	}
	return orchd.AgentStateWorking, nil
}

// Message reports that OpenCode's terminal accepts typed input and has no command that messages it.
func (a *OpencodeAdapter) Message(_ types.MessageRequest) *types.AdapterCommand { return nil }

// ExtractResult returns the text parts of the last assistant message printed by opencode run.
func (a *OpencodeAdapter) ExtractResult(_ context.Context, input types.ResultExtractionInput) (*string, error) {
	parts := []opencodeTextPart{}
	for _, record := range opencodeRunRecords(input.Output) {
		if record["type"] != "text" {
			continue
		}
		part, ok := record["part"].(map[string]any)
		if !ok {
			continue
		}
		body := text.TextValue(part["text"])
		if body == nil {
			continue
		}
		messageID := text.TextValue(part["messageID"])
		message := ""
		if messageID != nil {
			message = *messageID
		}
		parts = append(parts, opencodeTextPart{message: message, text: *body})
	}
	if len(parts) == 0 {
		return text.TextValue(pointerValue(input.Output)), nil
	}
	lastMessage := parts[len(parts)-1].message
	var builder strings.Builder
	for _, part := range parts {
		if part.message == lastMessage {
			builder.WriteString(part.text)
		}
	}
	value := builder.String()
	return &value, nil
}

type opencodeTextPart struct {
	message string
	text    string
}

func pointerValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func opencodeRunRecords(output *string) []map[string]any {
	if output == nil {
		return []map[string]any{}
	}
	lines := strings.Split(strings.ReplaceAll(*output, "\r\n", "\n"), "\n")
	records := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var value any
		if json.Unmarshal([]byte(line), &value) != nil {
			continue
		}
		if record, ok := value.(map[string]any); ok {
			records = append(records, record)
		}
	}
	return records
}

// ListModels reads OpenCode's provider/model list from the catalogue.
func (a *OpencodeAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	lines := strings.Split(strings.ReplaceAll(catalogue.Read("opencode", OpencodeModelsArgv, nil), "\r\n", "\n"), "\n")
	models := make([]orchd.HarnessModel, 0, len(lines))
	for _, line := range lines {
		spec := strings.TrimSpace(line)
		if opencodeModelLine.MatchString(spec) {
			models = append(models, orchd.HarnessModel{Spec: spec})
		}
	}
	return models
}

// WarmModels warms OpenCode's model catalogue.
func (a *OpencodeAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return catalogue.Warm(ctx, "opencode", OpencodeModelsArgv, nil)
}

// LifecycleCmd returns OpenCode's native restart command.
func (a *OpencodeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	if verb != types.LifecycleVerbRestart {
		return nil
	}
	return &types.LifecycleCommand{Text: "/exit"}
}

// OpencodeACP is OpenCode's ACP binding.
type OpencodeACP struct{}

func (OpencodeACP) Argv(types.SpawnOpts) []string         { return []string{"opencode", "acp"} }
func (OpencodeACP) Env(types.SpawnOpts) map[string]string { return map[string]string{} }
func (OpencodeACP) SharesSessions() bool                  { return true }
func (OpencodeACP) Install() types.Prerequisite           { return OpencodeAdapterValue().Install }

type opencodeACP struct{}

func (opencodeACP) Argv(opts types.SpawnOpts) []string         { return OpencodeACP{}.Argv(opts) }
func (opencodeACP) Env(opts types.SpawnOpts) map[string]string { return OpencodeACP{}.Env(opts) }
func (opencodeACP) SharesSessions() bool                       { return OpencodeACP{}.SharesSessions() }
func (opencodeACP) Install() types.Prerequisite                { return OpencodeACP{}.Install() }

type opencodeLifecycle struct{}

func (opencodeLifecycle) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	return (&OpencodeAdapter{}).LifecycleCmd(verb)
}

type opencodeResume struct{}

func (opencodeResume) Argv(opts types.SpawnOpts, sessionID string) []string {
	return []string{"opencode", "--session", sessionID}
}

type opencodeModels struct{ adapter *OpencodeAdapter }

func (m *opencodeModels) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	return m.adapter.ListModels(catalogue)
}
func (m *opencodeModels) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return m.adapter.WarmModels(ctx, catalogue)
}

// OpencodeAdapterInstance is the shared OpenCode adapter instance for command wiring.
var OpencodeAdapterInstance = OpencodeAdapterValue()
