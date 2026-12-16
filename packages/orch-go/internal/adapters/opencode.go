package adapters

import (
	"context"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The OpenCode installer supports the same platforms as other POSIX installers.
const opencodeInstallCommand = "curl -fsSL https://opencode.ai/v2/install | bash"

// modelsArgv asks opencode to list its models.
func (a *opencodeAdapter) modelsArgv() []string { return []string{"models"} }

var opencodeModelLine = regexp.MustCompile(`^[\w.-]+/[^` + js.SpaceClass + `]+$`)

// opencodeAdapter implements the capabilities provided by OpenCode.
type opencodeAdapter struct{ StateFallback bool }

// OpencodeAdapterValue is the OpenCode adapter's declared capabilities.
func OpencodeAdapterValue() types.AgentAdapter {
	marker, sessionID := opencodeSessionVariables()
	form := types.FormId("server")
	return types.AgentAdapter{
		Id:      orchd.Opencode,
		Harness: &opencodeAdapter{StateFallback: true},
		Install: types.Prerequisite{
			Install: &types.InstallCommands{types.HostOsLinux: opencodeInstallCommand, types.HostOsDarwin: opencodeInstallCommand, types.HostOsWindows: "npm i -g @opencode/cli"},
			DocsUrl: orchd.Some("https://opencode.ai/docs/"),
			SignIn:  orchd.Some("opencode auth login"),
		},
		PreferredForm:    orchd.Some(form),
		Models:           &opencodeModels{adapter: &opencodeAdapter{StateFallback: true}},
		ModelWarm:        &opencodeModels{adapter: &opencodeAdapter{StateFallback: true}},
		LifecycleControl: opencodeLifecycle{},
		Extensions:       types.Extensions{{Id: "native"}},
		Acp:              opencodeACP{},
		Server:           opencodeServerDriver(),
		Resume:           opencodeResume{},
		SessionEnvMarker: marker,
		SessionIdEnv:     sessionID,
	}
}

func opencodeSessionVariables() (marker, sessionID orchd.Optional[string]) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == "opencode" {
			return env.Marker, env.SessionID
		}
	}
	return orchd.Optional[string]{}, orchd.Optional[string]{}
}

// InteractiveArgv builds OpenCode's terminal program launch.
func (a *opencodeAdapter) InteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	return []string{"opencode"}, nil
}

// HeadlessCmd builds OpenCode's detached JSON-event launch command.
func (a *opencodeAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	return shared.BuildHeadlessArgv("opencode", []string{"run", "--format", "json"}, opts, prompt), nil
}

// DetectState classifies OpenCode process output and its exit status.
func (a *opencodeAdapter) DetectState(_ context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	if state, ok := shared.ExitedState(input.ExitCode, input.Signal); ok {
		return state, nil
	}
	return orchd.AgentStateWorking, nil
}

// Message reports that OpenCode's terminal accepts typed input and has no command that messages it.
func (a *opencodeAdapter) Message(_ types.MessageRequest) *types.AdapterCommand { return nil }

// ExtractResult returns the text parts of the last assistant message printed by opencode run.
func (a *opencodeAdapter) ExtractResult(_ context.Context, input types.ResultExtractionInput) (orchd.Optional[string], error) {
	parts := []opencodeTextPart{}
	for _, record := range opencodeRunRecords(input.Output) {
		if record.Type != "text" {
			continue
		}
		body := text.TextString(record.Part.Text)
		if !body.Set {
			continue
		}
		parts = append(parts, opencodeTextPart{message: js.Trim(string(record.Part.MessageID)), text: body.Value})
	}
	if len(parts) == 0 {
		if !input.Output.Set {
			return orchd.Optional[string]{}, nil
		}
		return text.TextString(input.Output.Value), nil
	}
	lastMessage := parts[len(parts)-1].message
	var builder strings.Builder
	for _, part := range parts {
		if part.message == lastMessage {
			builder.WriteString(part.text)
		}
	}
	return orchd.Some(builder.String()), nil
}

type opencodeTextPart struct {
	message string
	text    string
}

type opencodeRunRecord struct {
	Type string `json:"type"`
	Part struct {
		Text      string    `json:"text"`
		MessageID messageID `json:"messageID"`
	} `json:"part"`
}

func opencodeRunRecords(output orchd.Optional[string]) []opencodeRunRecord {
	if !output.Set {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(output.Value, "\r\n", "\n"), "\n")
	records := make([]opencodeRunRecord, 0, len(lines))
	for _, line := range lines {
		if js.Trim(line) == "" {
			continue
		}
		if record, err := decodeLoose[opencodeRunRecord]([]byte(line)); err == nil {
			records = append(records, record)
		}
	}
	return records
}

// ListModels reads OpenCode's provider/model list from the catalogue.
func (a *opencodeAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	lines := strings.Split(strings.ReplaceAll(catalogue.Read("opencode", a.modelsArgv(), orchd.Optional[string]{}), "\r\n", "\n"), "\n")
	models := make([]orchd.HarnessModel, 0, len(lines))
	for _, line := range lines {
		spec := js.Trim(line)
		if opencodeModelLine.MatchString(spec) {
			models = append(models, orchd.HarnessModel{Spec: spec})
		}
	}
	return models
}

// WarmModels warms OpenCode's model catalogue.
func (a *opencodeAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return catalogue.Warm(ctx, "opencode", a.modelsArgv(), orchd.Optional[string]{})
}

// LifecycleCmd returns OpenCode's native restart command.
func (a *opencodeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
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
	return (&opencodeAdapter{}).LifecycleCmd(verb)
}

type opencodeResume struct{}

func (opencodeResume) Argv(opts types.SpawnOpts, sessionID types.SessionId) ([]string, error) {
	return []string{"opencode", "--session", string(sessionID)}, nil
}

type opencodeModels struct{ adapter *opencodeAdapter }

func (m *opencodeModels) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	return m.adapter.ListModels(catalogue)
}
func (m *opencodeModels) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return m.adapter.WarmModels(ctx, catalogue)
}
