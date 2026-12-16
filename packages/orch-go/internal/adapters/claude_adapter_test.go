package adapters

import (
	"context"
	"os/exec"
	"testing"

	claude "github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaudeAdapterDeclaresItsRoles(t *testing.T) {
	declared := NewClaudeAdapter("/pkg", nil).Declared()
	if declared.Id != orchd.Claude {
		t.Fatalf("id %q", declared.Id)
	}
	for role, present := range map[string]bool{
		"harness": declared.Harness != nil, "resume": declared.Resume != nil, "thinking": declared.Thinking != nil,
		"lifecycle control": declared.LifecycleControl != nil, "session view": declared.SessionView != nil, "shim": declared.Shim != nil,
		"settings file": declared.SettingsFile != nil, "models": declared.Models != nil, "model warm": declared.ModelWarm != nil,
		"compaction": declared.Compaction != nil, "version": declared.Version != nil,
	} {
		if !present {
			t.Fatalf("the %s role is missing", role)
		}
	}
	if len(declared.Extensions) != 2 || declared.Extensions[0].Id != "mod" || declared.Extensions[1].Id != "hooks" {
		t.Fatalf("extensions %+v", declared.Extensions)
	}
	if !declared.CommandGate || declared.ReadOnly.Tools.PathField != claude.PathField {
		t.Fatal("command gate or read-only tools differ")
	}
}

func TestClaudeLifecycleAndEffort(t *testing.T) {
	adapter := NewClaudeAdapter("/pkg", nil)
	if cmd := adapter.LifecycleCmd(types.LifecycleVerbReset); cmd == nil || cmd.Text != "/clear" {
		t.Fatalf("reset %+v", cmd)
	}
	if cmd := adapter.LifecycleCmd(types.LifecycleVerbReload); cmd != nil {
		t.Fatalf("reload %+v", cmd)
	}
	efforts := map[types.ThinkingLevel]string{
		types.ThinkingLevelOff: "low", types.ThinkingLevelMinimal: "low", types.ThinkingLevelLow: "low",
		types.ThinkingLevelMedium: "medium", types.ThinkingLevelHigh: "high", types.ThinkingLevelXhigh: "xhigh", types.ThinkingLevelMax: "max",
	}
	for level, effort := range efforts {
		args := adapter.LaunchArgs(level)
		if len(args) != 2 || args[0] != "--effort" || args[1] != effort {
			t.Fatalf("%s: %v", level, args)
		}
	}
}

func TestReportedRefusalNamesTheFirstError(t *testing.T) {
	report, err := decodeLoose[validateReport]([]byte(`{"success":false,"manifest":{"errors":[{"message":"bad manifest"}]},"contents":[{"errors":[{"message":"bad skill"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := reportedRefusal(report); got == nil || *got != "bad manifest" {
		t.Fatalf("refusal %v", got)
	}
	passing, err := decodeLoose[validateReport]([]byte(`{"success":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := reportedRefusal(passing); got != nil {
		t.Fatalf("passing report refused %q", *got)
	}
	bare, err := decodeLoose[validateReport]([]byte(`{"success":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := reportedRefusal(bare); got == nil || *got != "claude plugin validate failed" {
		t.Fatalf("bare refusal %v", got)
	}
}

func TestClaudeRefusalWithRunner(t *testing.T) {
	missing := claudeRefusal(1000, func(context.Context, run.Command) ([]byte, error) { return nil, exec.ErrNotFound })
	if got, err := missing("/plugin"); err != nil || got != nil {
		t.Fatalf("missing claude: %v %v", got, err)
	}
	invalid := claudeRefusal(1000, func(_ context.Context, command run.Command) ([]byte, error) {
		if command.Name != claudeBin || command.Args[0] != "plugin" {
			t.Fatalf("command %+v", command)
		}
		return []byte(`{"success":false,"manifest":{"errors":[{"message":"bad manifest"}]}}`), nil
	})
	if got, err := invalid("/plugin"); err != nil || got == nil || *got != "bad manifest" {
		t.Fatalf("invalid plugin: %v %v", got, err)
	}
	silent := claudeRefusal(1000, func(context.Context, run.Command) ([]byte, error) { return []byte("not json"), nil })
	if got, err := silent("/plugin"); err != nil || got != nil {
		t.Fatalf("silent claude: %v %v", got, err)
	}
}

func TestWithWorkerPluginDisablesOrchPlugin(t *testing.T) {
	current, err := schema.Decode([]byte(`{"enabledPlugins":{"other@x":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	plugins := withWorkerPlugin(current).Get("enabledPlugins")
	if plugins == nil || plugins.Get(claudePluginID) == nil || plugins.Get(claudePluginID).Bool {
		t.Fatal("orch's plugin is not disabled")
	}
	if plugins.Get("other@x") == nil || !plugins.Get("other@x").Bool {
		t.Fatal("another plugin's switch was lost")
	}
}
