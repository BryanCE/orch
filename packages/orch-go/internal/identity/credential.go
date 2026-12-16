package identity

import (
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
)

// SessionProcessPid returns the process a driving session is.
func SessionProcessPid(session *orchd.CallerSession) int {
	if session != nil && session.Pid != nil {
		return int(*session.Pid)
	}
	return os.Getppid()
}

// CallerCredentialOf returns everything the caller's own environment says, read once, sent to orchd.
func CallerCredential(getenv func(string) string) orchd.Caller {
	session := session.CallerSession(getenv)
	launchCredential, _ := launch.LaunchCredentialValue(getenv)
	return orchd.Caller{Launch: launchCredential.Pointer(), Session: session, Pid: int64(SessionProcessPid(session))}
}
