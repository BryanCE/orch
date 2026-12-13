package client

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NonEmpty returns undefined for an empty string.
func NonEmpty(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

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
func SessionClaim(getenv func(string) string, orchDir types.OrchDir, label *string, harnessSession *HarnessSession) (orchd.SessionClaim, error) {
	paths := EndpointPaths(getenv, runtime.GOOS, os.TempDir(), getenv("HOME"), orchDir)
	tokenData, err := os.ReadFile(paths.Token)
	if err != nil {
		return orchd.SessionClaim{}, err
	}
	var callerSession *orchd.CallerSession
	if harnessSession == nil {
		callerSession = session.CallerSession(getenv)
		if callerSession != nil && callerSession.SessionId == nil && callerSession.Pid == nil {
			return orchd.SessionClaim{}, fmt.Errorf("%s session exported no session id and no session pid; orch cannot tell which process it is", callerSession.HarnessId)
		}
	}
	harness := ""
	var sessionToken *string
	pid := 0
	if harnessSession != nil {
		harness = harnessSession.Harness
		sessionToken = nonempty(harnessSession.SessionToken)
		pid = harnessSession.Pid
	} else {
		if configured := strings.TrimSpace(getenv("ORCH_HARNESS")); configured != "" {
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
	space := strings.TrimSpace(getenv("ORCH_SPACE"))
	var spaceValue *string
	if space != "" {
		spaceValue = &space
	}
	return orchd.SessionClaim{
		Token: strings.TrimSpace(string(tokenData)), Pid: int64(pid), SessionToken: sessionToken, Harness: harness,
		Cwd: mustGetwd(), Label: label, Space: spaceValue,
		PlexerEnv: shared.PlexerEnvMarkers(currentEnvironment(getenv)),
	}, nil
}

// HarnessSession identifies a session reported by a harness bridge.
type HarnessSession struct {
	Harness      string
	SessionToken *string
	Pid          int
}

func nonempty(value *string) *string {
	if value != nil && *value != "" {
		return value
	}
	return nil
}

func currentEnvironment(_ func(string) string) shared.PlexerEnv {
	env := make(shared.PlexerEnv)
	for _, entry := range os.Environ() {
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
