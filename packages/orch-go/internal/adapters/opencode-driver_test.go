package adapters_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// silentServer is an opencode server that answers nothing: only its address, pid, environment and exit are read.
type silentServer struct{ exited <-chan struct{} }

func (silentServer) URL() string                                             { return "http://127.0.0.1:4096" }
func (silentServer) Pid() int                                                { return 4242 }
func (silentServer) ClientEnv() map[string]string                            { return map[string]string{"A": "1"} }
func (server silentServer) Exited() <-chan struct{}                          { return server.exited }
func (silentServer) OnStderr(func(text string))                              {}
func (silentServer) Listen(context.Context, adapters.XserverListener) func() { return func() {} }
func (silentServer) Call(context.Context, string, string, adapters.XrequestBody) (json.RawMessage, error) {
	return nil, nil
}

func TestTerminalArgvAttachesToTheSession(t *testing.T) {
	got := adapters.XterminalArgv(adapters.XlendServer(silentServer{}), "ses_1", "/work")
	want := []string{"opencode", "--server", "http://127.0.0.1:4096", "--session", "ses_1", "/work"}
	if !slices.Equal(got, want) {
		t.Fatalf("argv = %#v", got)
	}
}

func TestLaunchOfCarriesModelThinkingAndEnv(t *testing.T) {
	model := "p/m"
	thinking := types.ThinkingLevelOff
	launch := adapters.XlaunchOf(types.BackendSpawnOpts{Model: orchd.Some(model), Thinking: orchd.Some(thinking)}, map[string]string{"K": "v"})
	if launch.Model != orchd.Some(model) || launch.Thinking != orchd.Some(thinking) || launch.Env["K"] != "v" {
		t.Fatalf("launch = %#v", launch)
	}
}

func TestSessionOpenCwdReadsBothKinds(t *testing.T) {
	for _, open := range []types.SessionOpen{types.SessionOpenNew{Cwd: "/a"}, types.SessionOpenExisting{Cwd: "/a", SessionId: "s"}} {
		cwd, err := adapters.XsessionOpenCwd(open)
		if err != nil || cwd != "/a" {
			t.Fatalf("cwd = %q, err = %v", cwd, err)
		}
	}
}

func TestDriverSharesAndReopens(t *testing.T) {
	driver := adapters.OpencodeDriver(adapters.XnewOpencodeServerOwner())
	if !driver.SharesSessions() {
		t.Fatal("an opencode session lives in opencode's own store")
	}
	reopens, err := driver.Reopens(context.Background(), nil, types.OrchSettings{})
	if err != nil || !reopens {
		t.Fatalf("reopens = %v, err = %v", reopens, err)
	}
	if driver.Terminal().ClientEnv()[adapters.XpasswordEnv] == "" {
		t.Fatal("the terminal client carries no server password")
	}
}

func TestServerDriverIsOneDriver(t *testing.T) {
	if adapters.XopencodeServerDriver() != adapters.XopencodeServerDriver() {
		t.Fatal("orchd runs one opencode server driver")
	}
}

func TestConnectionProcessIsTheSharedServer(t *testing.T) {
	released := false
	exited := make(chan struct{})
	connection := adapters.NewOpencodeConnection(adapters.XlendServer(silentServer{exited: exited}), func() { released = true })
	process := connection.Process()
	if process.Pid != 4242 || !process.Shared || process.Exited != (<-chan struct{})(exited) {
		t.Fatalf("process = %#v", process)
	}
	process.OnStderr(func(string) { t.Fatal("a shared server's stderr is not any one agent's") })
	process.Release()
	if !released {
		t.Fatal("release was not passed through")
	}
}

func TestTerminalSessionAttachesProgramAndReleases(t *testing.T) {
	released := false
	session := adapters.NewOpencodeTerminalSession(adapters.XlendServer(silentServer{}), func() { released = true }, "ses_1", "/work")
	if !slices.Equal(session.Argv(), []string{"opencode", "--server", "http://127.0.0.1:4096", "--session", "ses_1", "/work"}) {
		t.Fatalf("argv = %#v", session.Argv())
	}
	if session.Env()["A"] != "1" || session.SessionID() != "ses_1" {
		t.Fatalf("env = %#v, id = %q", session.Env(), session.SessionID())
	}
	session.Release()
	if !released {
		t.Fatal("release was not passed through")
	}
}
