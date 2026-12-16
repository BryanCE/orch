package spawn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func testSettings() types.OrchSettings {
	var settings types.OrchSettings
	adapter := orchd.Claude
	settings.Defaults.Adapter = orchd.Some(adapter)
	settings.Defaults.Models = map[types.AdapterId]string{orchd.Claude: "opus", orchd.Codex: "", orchd.Omp: "", orchd.Opencode: "", orchd.Pi: ""}
	return settings
}

func TestParseSpawnFlags(t *testing.T) {
	flags, err := ParseSpawnFlags([]string{"a", "b", "--prompt", "x", "--model", "m", "--tab", "t", "--dir", "/work", "--lane", "fast", "--form", "acp", "--json", "--worktree"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(flags.Positional, ",") != "a,b" || flags.Cwd != "/work" || !flags.DirFlag.Set || !flags.JSON || !flags.Worktree.Wanted {
		t.Fatalf("flags = %+v", flags)
	}
	if !flags.Tab.Set || flags.Tab.Value != "t" || !flags.Lane.Set || flags.Lane.Value != "fast" || !flags.Form.Set || flags.Form.Value != types.FormIdAcp {
		t.Fatalf("flags = %+v", flags)
	}
	if _, err := ParseSpawnFlags([]string{"--bogus"}); err == nil {
		t.Fatal("unknown flag should fail")
	}
}

func TestSpawnFlagsOfRefusals(t *testing.T) {
	if _, err := ParseSpawnFlags([]string{"a", "--form", "nope"}); err == nil || !strings.HasPrefix(err.Error(), "--form takes one of tui, oneshot, acp, server\nusage: ") {
		t.Fatalf("err = %v", err)
	}
	if _, err := ParseSpawnFlags([]string{"a", "--lane", " x"}); err == nil || !strings.HasPrefix(err.Error(), "--lane takes a name: non-blank, no space at either end\n") {
		t.Fatalf("err = %v", err)
	}
}

func TestWorktreeFlagsOf(t *testing.T) {
	invocation, err := commands.ParseCommand("spawn", []string{"a", "--worktree-provider", "git"})
	if err != nil {
		t.Fatal(err)
	}
	got := WorktreeFlagsOf(invocation.Flags)
	if got.Wanted || !got.Provider.Set || got.Provider.Value != "git" {
		t.Fatalf("got = %+v", got)
	}
}

func TestResolveWorktreeIntent(t *testing.T) {
	flags, err := ParseSpawnFlags([]string{"a"})
	if err != nil {
		t.Fatal(err)
	}
	settings := testSettings()
	if intent, err := ResolveWorktreeIntent(flags.At, WorktreeFlags{}, settings); err != nil || intent != nil {
		t.Fatalf("intent = %v, %v", intent, err)
	}
	settings.Worktrees.Provider = orchd.Worktrunk
	if intent, err := ResolveWorktreeIntent(flags.At, WorktreeFlags{Wanted: true}, settings); err != nil || intent == nil || intent.Provider != orchd.Worktrunk {
		t.Fatalf("intent = %v, %v", intent, err)
	}
	git := "git"
	if intent, err := ResolveWorktreeIntent(flags.At, WorktreeFlags{Provider: orchd.Some(git)}, settings); err != nil || intent == nil || intent.Provider != orchd.Git {
		t.Fatalf("intent = %v, %v", intent, err)
	}
	bad := "svn"
	if _, err := ResolveWorktreeIntent(flags.At, WorktreeFlags{Provider: orchd.Some(bad)}, settings); err == nil || !strings.HasPrefix(err.Error(), "--worktree-provider takes one of git, worktrunk\n") {
		t.Fatalf("err = %v", err)
	}
}

func TestResolveLaunchAgent(t *testing.T) {
	model := "sonnet"
	thinking := "low"
	got, err := ResolveLaunchAgent(types.AgentFlags{ModelFlag: orchd.Some(model), ThinkingFlag: orchd.Some(thinking)}, testSettings())
	if err != nil {
		t.Fatal(err)
	}
	if got.Harness != orchd.Claude || got.Model == "" {
		t.Fatalf("got = %+v", got)
	}
}

func TestResolveSpawnSettings(t *testing.T) {
	dir := t.TempDir()
	flags, err := ParseSpawnFlags([]string{"a", "b", "--prompt", "do it", "--thinking", "low", "--dir", dir, "--read-only", "--out", "out", "--lane", "fast"})
	if err != nil {
		t.Fatal(err)
	}
	request, err := ResolveSpawnSettings(flags, testSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(request.Params.Agents) != 2 || request.Params.Agents[0].Name != "a" || request.Params.Agents[1].Name != "b" {
		t.Fatalf("agents = %+v", request.Params.Agents)
	}
	agent := request.Params.Agents[0]
	if !agent.Prompt.Set || !strings.Contains(agent.Prompt.Value, "do it") || agent.ReadOnly == nil || !agent.ReadOnly.Out.Set || agent.ReadOnly.Out.Value != filepath.Join(dir, "out") {
		t.Fatalf("agent = %+v", agent)
	}
	if request.Params.Cwd != dir || !request.Params.Lane.Set || request.Params.Lane.Value != "fast" || request.Params.Worktree != nil {
		t.Fatalf("params = %+v", request.Params)
	}
}

func TestResolveSpawnSettingsRefusals(t *testing.T) {
	cases := []struct {
		want string
		args []string
	}{
		{"--host needs --dir", []string{"a", "--host", "far", "--prompt", "x"}},
		{"--out names where", []string{"a", "--out", "o", "--prompt", "x"}},
		{"give the task as", []string{"a", "--prompt", "x", "--file", "f"}},
		{"--prompt accepts one value", []string{"a", "b", "c", "--prompt", "x", "--prompt", "y"}},
		{"--file - reads stdin once", []string{"a", "b", "--file", "-", "--file", "-"}},
		{"--host runs the agents with no", []string{"a", "--host", "far", "--dir", "/d", "--plexer", "tmux"}},
		{"--host cannot make a worktree on", []string{"a", "--host", "far", "--dir", "/d", "--worktree"}},
	}
	for _, c := range cases {
		flags, err := ParseSpawnFlags(c.args)
		if err != nil {
			t.Fatalf("%s: %v", c.want, err)
		}
		if _, err := ResolveSpawnSettings(flags, testSettings()); err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Fatalf("%s: err = %v", c.want, err)
		}
	}
}

func TestResolveSpawnSettingsTasksFile(t *testing.T) {
	dir := t.TempDir()
	tasks := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(tasks, []byte(`["one","two"]`), 0o600); err != nil {
		t.Fatal(err)
	}
	flags, err := ParseSpawnFlags([]string{"a", "b", "--tasks", tasks, "--thinking", "low"})
	if err != nil {
		t.Fatal(err)
	}
	request, err := ResolveSpawnSettings(flags, testSettings())
	if err != nil {
		t.Fatal(err)
	}
	if p := request.Params.Agents[1].Prompt; !p.Set || !strings.Contains(p.Value, "two") {
		t.Fatalf("prompt = %v", p)
	}
	flags, _ = ParseSpawnFlags([]string{"a", "--tasks", tasks})
	if _, err := ResolveSpawnSettings(flags, testSettings()); err == nil || err.Error() != "--tasks must be a JSON array of exactly 1 strings" {
		t.Fatalf("err = %v", err)
	}
}
