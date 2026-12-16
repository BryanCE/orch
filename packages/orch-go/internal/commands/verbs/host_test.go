package verbs_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type fixedSettings struct{ current types.OrchSettings }

func (f fixedSettings) File() types.SettingsFilePath                { return "" }
func (f fixedSettings) Scope() types.SettingsScope                  { return types.GlobalSettingsScope{} }
func (f fixedSettings) Current() (types.OrchSettings, error)        { return f.current, nil }
func (f fixedSettings) CurrentOrNull() (*types.OrchSettings, error) { return &f.current, nil }
func (f fixedSettings) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (f fixedSettings) Text() (orchd.Optional[string], error)       { return orchd.Optional[string]{}, nil }
func (f fixedSettings) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (f fixedSettings) Reload() (*types.OrchSettings, error) { return &f.current, nil }
func (f fixedSettings) Update(context.Context, func(current orchd.Optional[string]) (string, error)) error {
	return nil
}

func textOf(value string) *string { return &value }

func TestHostCallTimeoutMs(t *testing.T) {
	current := types.OrchSettings{}
	current.Links.ConnectTimeoutS = 10
	current.Links.RequestTimeoutMS = 2500
	got, err := verbs.HostCallTimeoutMs(types.DaemonClient{Settings: fixedSettings{current: current}})
	if err != nil || got != 12500 {
		t.Errorf("HostCallTimeoutMs = %d, %v", got, err)
	}
}

func TestCells(t *testing.T) {
	if got := verbs.LastSeenCell(orchd.HostLinkView{}, 0); got != "never" {
		t.Errorf("lastSeenCell = %q", got)
	}
	if got := verbs.CommitCell(orchd.Optional[string]{}); got != "source" {
		t.Errorf("commitCell(nil) = %q", got)
	}
	if got := verbs.CommitCell(orchd.Some("abc")); got != "abc" {
		t.Errorf("commitCell = %q", got)
	}
	if got := verbs.LinkCell(orchd.HostLinkView{State: "backoff"}); got != "reconnecting" {
		t.Errorf("linkCell(backoff) = %q", got)
	}
	if got := verbs.LinkCell(orchd.HostLinkView{State: "up"}); got != "up" {
		t.Errorf("linkCell(up) = %q", got)
	}
}

func TestSkewWarning(t *testing.T) {
	local := verbs.LocalBuild{Version: "1.0.0", Commit: orchd.Some("aaa")}
	if got := verbs.SkewWarning("box", orchd.HostGreeting{Version: "0.9.0"}, local); got == nil || *got != "warning: box runs orch 0.9.0; this machine runs 1.0.0." {
		t.Errorf("version skew = %v", got)
	}
	if got := verbs.SkewWarning("box", orchd.HostGreeting{Version: "1.0.0", Commit: orchd.Some("bbb")}, local); got == nil || *got != "warning: box runs orch built from bbb; this machine runs aaa." {
		t.Errorf("commit skew = %v", got)
	}
	if got := verbs.SkewWarning("box", orchd.HostGreeting{Version: "1.0.0", Commit: orchd.Some("aaa")}, local); got != nil {
		t.Errorf("matching builds warn: %v", *got)
	}
	if got := verbs.SkewWarning("box", orchd.HostGreeting{Version: "1.0.0"}, local); got != nil {
		t.Errorf("a remote from source warns: %v", *got)
	}
	if got := verbs.SkewWarning("box", orchd.HostGreeting{Version: "1.0.0", Commit: orchd.Some("bbb")}, verbs.LocalBuild{Version: "1.0.0"}); got != nil {
		t.Errorf("a local from source warns: %v", *got)
	}
}

func TestReasonCell(t *testing.T) {
	local := verbs.LocalBuild{Version: "1.0.0"}
	retry := 10500.0
	attempt := int64(2)
	view := orchd.HostLinkView{Name: "box", Reason: orchd.Some("connection refused"), RetryAt: orchd.Some(retry), Attempt: orchd.Some(attempt)}
	if got := verbs.ReasonCell(view, local, 1000); got != "connection refused. Dial 3 in 10s" {
		t.Errorf("reasonCell = %q", got)
	}
	if got := verbs.ReasonCell(view, local, 20000); got != "connection refused. Dial 3 in 0s" {
		t.Errorf("a past retry waits 0s, got %q", got)
	}
	if got := verbs.ReasonCell(orchd.HostLinkView{Reason: orchd.Some("down")}, local, 0); got != "down" {
		t.Errorf("no retry = %q", got)
	}
	up := orchd.HostLinkView{Name: "box", Greeting: &orchd.HostGreeting{Version: "1.0.0"}}
	if got := verbs.ReasonCell(up, local, 0); got != "" {
		t.Errorf("an up link in step = %q", got)
	}
}

func TestFormatHostsTable(t *testing.T) {
	hosts := []orchd.HostLinkView{{Name: "box", Dest: "me@box", State: "down", Reason: orchd.Some("refused")}}
	lines := strings.Split(verbs.FormatHostsTable(hosts, verbs.LocalBuild{Version: "1.0.0"}, 0), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "NAME") || !strings.HasPrefix(lines[2], "box") {
		t.Fatalf("table = %q", lines)
	}
	for _, want := range []string{"me@box", "down", "never", "refused"} {
		if !strings.Contains(lines[2], want) {
			t.Errorf("row %q lacks %q", lines[2], want)
		}
	}
	if got := verbs.FormatHostsTable(nil, verbs.LocalBuild{}, 0); strings.Count(got, "\n") != 1 {
		t.Errorf("an empty table is a header and a rule, got %q", got)
	}
}

func TestPlaceOnAndUnusableOrch(t *testing.T) {
	wsl, windows := orchd.HostShell(types.HostShellWsl), orchd.HostShell(types.HostShellWindows)
	if got := verbs.PlaceOn("box", types.HostSettings{Shell: wsl}); got != "inside WSL on box" {
		t.Errorf("wsl = %q", got)
	}
	if got := verbs.PlaceOn("box", types.HostSettings{Shell: windows}); got != "on Windows on box" {
		t.Errorf("windows = %q", got)
	}
	if got := verbs.PlaceOn("box", types.HostSettings{}); got != "on box" {
		t.Errorf("posix = %q", got)
	}
	if got := verbs.UnusableOrch("box", types.HostSettings{}, nil); got == nil || !strings.Contains(*got, "there is no orch on box") {
		t.Errorf("no orch = %v", got)
	}
	if got := verbs.UnusableOrch("box", types.HostSettings{Shell: wsl}, textOf("/mnt/c/orch")); got == nil || !strings.Contains(*got, "Windows' install") {
		t.Errorf("windows orch under wsl = %v", got)
	}
	if got := verbs.UnusableOrch("box", types.HostSettings{Shell: wsl}, textOf("/usr/bin/orch")); got != nil {
		t.Errorf("a wsl orch is usable: %v", *got)
	}
	if got := verbs.UnusableOrch("box", types.HostSettings{}, textOf("/mnt/c/orch")); got != nil {
		t.Errorf("a posix host takes any orch: %v", *got)
	}
}

func TestAuthorizeInstructions(t *testing.T) {
	got := verbs.AuthorizeInstructions("box", wire.HostKeyResult{Where: "~/.ssh/authorized_keys", Command: "ssh-ed25519 AAAA"})
	want := "On box, in ~/.ssh/authorized_keys, paste:\n\n  ssh-ed25519 AAAA\n\nThen, here:\n\n  orch host check box\n"
	if got != want {
		t.Errorf("authorizeInstructions = %q", got)
	}
}

func invocationWith(singles map[string]string) cli.Invocation {
	return cli.Invocation{Flags: cli.ParsedFlags{Singles: singles}}
}

func TestHostFromFlags(t *testing.T) {
	host, err := verbs.HostFromFlags(invocationWith(map[string]string{"--dest": "me@box", "--port": "2222", "--shell": "wsl"}), nil)
	if err != nil || host.Dest != "me@box" || host.Port != orchd.Some(int64(2222)) || types.HostShell(host.Shell) != types.HostShellWsl {
		t.Errorf("fresh host = %+v, %v", host, err)
	}
	saved := types.HostSettings{Dest: "old@box", Port: orchd.Some(int64(22))}
	kept, err := verbs.HostFromFlags(invocationWith(map[string]string{}), &saved)
	if err != nil || kept.Dest != "old@box" || kept.Port != orchd.Some(int64(22)) {
		t.Errorf("kept host = %+v, %v", kept, err)
	}
}

func TestHostFromFlagsRefuses(t *testing.T) {
	if _, err := verbs.HostFromFlags(invocationWith(map[string]string{}), nil); err == nil {
		t.Error("a host with no destination is a usage error")
	}
	for _, refused := range []struct {
		flags map[string]string
		want  string
	}{
		{map[string]string{"--dest": "a@b", "--port": "0x"}, "--port 0x is not a port number"},
		{map[string]string{"--dest": "a@b", "--shell": "fish"}, "--shell fish is not one of posix, wsl, windows"},
	} {
		if _, err := verbs.HostFromFlags(invocationWith(refused.flags), nil); err == nil || err.Error() != refused.want {
			t.Errorf("%v: %v, want %q", refused.flags, err, refused.want)
		}
	}
}

func TestPinnedOrigin(t *testing.T) {
	if _, err := verbs.PinnedOrigin(invocationWith(map[string]string{})); err == nil {
		t.Error("serve without an origin is a usage error")
	}
	if _, err := verbs.PinnedOrigin(invocationWith(map[string]string{"--origin": ""})); err == nil {
		t.Error("an empty origin is a usage error")
	}
}

func TestHostNamePattern(t *testing.T) {
	for _, good := range []string{"box", "my_box-2"} {
		if !verbs.HostName.MatchString(good) {
			t.Errorf("%q should be a host name", good)
		}
	}
	for _, bad := range []string{"", "a.b", "a b", "a/b"} {
		if verbs.HostName.MatchString(bad) {
			t.Errorf("%q should not be a host name", bad)
		}
	}
}
