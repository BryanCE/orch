package client

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AnnounceUnleasedAgents prints the daemon's once-per-session orphan list. The daemon sends it only on the session's first
// registration; the caller chooses the output channel.
func AnnounceUnleasedAgents(identity orchd.RegisteredSession, write func(string)) {
	if len(identity.Unleased) == 0 {
		return
	}
	write(fmt.Sprintf("%d orphan agent(s) exist - orch adopt to list them.\n", len(identity.Unleased)))
}

// SessionClaim builds the caller facts only the caller can know for session registration: its process,
// its raw environment markers, its cwd and the daemon token. orchd reads the process's start token and detects the plexer itself.
func SessionClaim(ctx context.Context, getenv func(string) string, environ func() []string, orchDir types.OrchDir, label string, harnessSession *HarnessSession) (orchd.SessionClaim, error) {
	paths := EndpointPaths(ctx, getenv, runtime.GOOS, os.TempDir(), getenv("HOME"), orchDir)
	tokenData, err := os.ReadFile(paths.Token)
	if err != nil {
		return orchd.SessionClaim{}, err
	}
	var callerSession *orchd.CallerSession
	if harnessSession == nil {
		callerSession = session.CallerSession(getenv)
		if callerSession != nil && !callerSession.SessionId.Set && !callerSession.Pid.Set {
			return orchd.SessionClaim{}, fmt.Errorf("%s session exported no session id and no session pid; orch cannot tell which process it is", callerSession.HarnessId)
		}
	}
	harness := ""
	var sessionToken orchd.Optional[string]
	pid := 0
	if harnessSession != nil {
		harness = harnessSession.Harness
		sessionToken = orchd.NonEmpty(harnessSession.SessionToken.Value)
		pid = harnessSession.Pid
	} else {
		if configured := js.Trim(getenv("ORCH_HARNESS")); configured != "" {
			harness = configured
		} else if callerSession != nil {
			harness = callerSession.HarnessId
		} else {
			harness = launch.OperatorHarnessId
		}
		if callerSession != nil {
			sessionToken = callerSession.SessionId
			pid = identity.SessionProcessPid(callerSession)
		} else {
			pid = os.Getppid()
		}
	}
	space := js.Trim(getenv("ORCH_SPACE"))
	return orchd.SessionClaim{
		Token: js.Trim(string(tokenData)), Pid: int64(pid), SessionToken: sessionToken.PatchOrKeep(), Harness: harness,
		Cwd: mustGetwd(), Label: label, Space: orchd.NonEmpty(space).PatchOrKeep(),
		PlexerEnv: shared.PlexerEnvMarkers(currentEnvironment(environ)),
	}, nil
}

// HarnessSession identifies a session reported by a harness bridge.
type HarnessSession struct {
	Harness      string
	SessionToken orchd.Optional[string]
	Pid          int
}

func currentEnvironment(environ func() []string) shared.PlexerEnv {
	env := make(shared.PlexerEnv)
	for _, entry := range environ() {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			env[name] = value
		}
	}
	return env
}

func mustGetwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return cwd
}
