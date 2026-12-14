package identity

import (
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
)

// CallerCredential is everything the caller's own environment says, sent once to orchd.
type CallerCredentialData struct {
	Launch  *string              `json:"launch"`
	Session *orchd.CallerSession `json:"session"`
	Pid     int                  `json:"pid"`
}

// Caller is the credential as the protocol's caller.
func (c CallerCredentialData) Caller() orchd.Caller {
	return orchd.Caller{Launch: c.Launch, Pid: int64(c.Pid), Session: c.Session}
}

// SessionProcessPid returns the process a driving session is.
func SessionProcessPid(session *orchd.CallerSession) int {
	if session != nil && session.Pid != nil {
		return int(*session.Pid)
	}
	return os.Getppid()
}

// CallerCredentialOf returns everything the caller's own environment says, read once, sent to orchd.
func CallerCredential(getenv func(string) string) CallerCredentialData {
	session := session.CallerSession(getenv)
	launchCredential, _ := launch.LaunchCredentialValue(getenv)
	return CallerCredentialData{Launch: launchCredential, Session: session, Pid: SessionProcessPid(session)}
}
