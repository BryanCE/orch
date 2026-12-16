// `orch whoami`: everything orchd holds for the caller, beside what the caller sent. Registers nothing.
package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func orNone(value orchd.Optional[string]) string {
	if !value.Set {
		return "none"
	}
	return value.Value
}

func orDefault(value orchd.Optional[string]) string {
	if !value.Set {
		return "default"
	}
	return value.Value
}

func timestamp(at float64) string { return format.FormatTimestamp(at, "second") }

// callerWords says what kind of caller orchd sees, in words.
func callerWords(self CallerSelf, caller orchd.Caller) string {
	if self.Kind == "operator" {
		return "the human (operator)"
	}
	if self.Kind == "agent" {
		return "a spawned agent"
	}
	harness := "harness"
	if caller.Session != nil {
		harness = caller.Session.HarnessId
	}
	return "a " + harness + " session"
}

func roleOfView(view orchd.AgentView) string {
	return policy.RoleOf(struct {
		ID          types.AgentId `json:"id"`
		RootAgentID types.AgentId `json:"rootAgentId"`
	}{ID: types.AgentId(view.Id), RootAgentID: types.AgentId(view.RootAgentId)})
}

// rowLines is the row: identity, provenance, lease, environment, tuning, ending.
func rowLines(self CallerSelf, view orchd.AgentView) []string {
	environment := view.Environment
	heldBy := "nobody"
	if view.HeldBy != nil {
		heldBy = view.HeldBy.OrchId + " since " + timestamp(view.HeldBy.Since)
	}
	spawnedBy := "nobody"
	if view.SpawnedByName.Set {
		spawnedBy = view.SpawnedByName.Value
	}
	depth := fmt.Sprint(self.Depth)
	lines := []string{
		fmt.Sprintf("harness %s, label %s, created %s", view.HarnessId, orNone(view.Label), timestamp(view.CreatedAt)),
		fmt.Sprintf("role %s, space %s, depth %s, spawned by %s", policy.Term(roleOfView(view)), orNone(self.Space), depth, spawnedBy),
		"held by " + heldBy,
		"cwd " + environment.Cwd,
		fmt.Sprintf("plexer %s, handle %s, worktree %s, branch %s", orNone(environment.Plexer), orNone(environment.Handle), orNone(environment.Worktree), orNone(environment.Branch)),
		fmt.Sprintf("model %s, thinking %s", orDefault(view.Tuning.Model), orDefault(view.Tuning.Thinking)),
	}
	if view.EndedAt.Set {
		lines = append(lines, "ended "+timestamp(view.EndedAt.Value))
	}
	return lines
}

// storedLines say what orchd stored at registration: the process it keys liveness on, the session token.
func storedLines(stored orchd.StoredIdentity) []string {
	process := stored.Process
	processLine := "stored process none"
	if process != nil {
		host := "an unknown host"
		if process.Host != nil {
			host = fmt.Sprintf("%s (%s)", process.Host.Name, process.Host.Os)
		}
		processLine = fmt.Sprintf("stored process %d on %s, since %s, %s", process.Pid, host, timestamp(process.Since), process.Liveness)
	}
	claimed := "never"
	if stored.ClaimedAt.Set {
		claimed = timestamp(stored.ClaimedAt.Value)
	}
	return []string{processLine, fmt.Sprintf("stored session token %s, claimed %s", orNone(stored.SessionToken), claimed)}
}

// sentLines are the credential this command sent: process, harness marker, launch id.
func sentLines(caller orchd.Caller) []string {
	session := caller.Session
	lines := []string{fmt.Sprintf("sent process %d", caller.Pid)}
	if session == nil {
		lines = append(lines, "sent no harness marker")
	} else {
		sessionPid := "none"
		if session.Pid.Set {
			sessionPid = fmt.Sprint(session.Pid.Value)
		}
		lines = append(lines, fmt.Sprintf("sent harness marker %s, session id %s, session pid %s", session.HarnessId, orNone(session.SessionId), sessionPid))
	}
	if caller.Launch.Set {
		lines = append(lines, "sent launch credential "+caller.Launch.Value)
	}
	return lines
}

// mismatchLines say where the stored row and this caller disagree: the sign of a row filed under the wrong process.
func mismatchLines(view orchd.AgentView, stored orchd.StoredIdentity, caller orchd.Caller) []string {
	sentHarness := launch.OperatorHarnessId
	if caller.Session != nil {
		sentHarness = caller.Session.HarnessId
	}
	lines := []string{}
	if view.HarnessId != sentHarness {
		lines = append(lines, fmt.Sprintf("warning: the row's harness is %s, but this caller is %s", view.HarnessId, sentHarness))
	}
	if stored.Process != nil && stored.Process.Pid != caller.Pid {
		lines = append(lines, fmt.Sprintf("warning: the stored process %d is not this caller's process %d", stored.Process.Pid, caller.Pid))
	}
	return lines
}

func indented(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = "  " + line
	}
	return out
}

func whoamiText(self CallerSelf, caller orchd.Caller) string {
	view := self.View
	if view == nil || self.Stored == nil {
		return strings.Join(append([]string{fmt.Sprintf("You are %s. orch has no row for this caller.", callerWords(self, caller))}, indented(sentLines(caller))...), "\n")
	}
	details := append(append(rowLines(self, *view), storedLines(*self.Stored)...), sentLines(caller)...)
	lines := append([]string{fmt.Sprintf("You are %s (%s), %s.", view.Name, view.Id, callerWords(self, caller))}, indented(details)...)
	return strings.Join(append(lines, mismatchLines(*view, *self.Stored, caller)...), "\n")
}

func whoamiJSON(self CallerSelf, caller orchd.Caller) (string, error) {
	text, err := orchjson.Stringify(orchd.WhoamiOutput{
		Caller: caller,
		Self:   self,
	}, true)
	if err != nil {
		return "", err
	}
	return text + "\n", nil
}

// CmdWhoami prints who orchd sees as the caller of this terminal.
func CmdWhoami(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("whoami", args)
	if err != nil {
		return err
	}
	caller := identity.CallerCredential(services.Getenv)
	self, err := WhoAmI(ctx, out, DaemonClientOf(services), &caller)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		text, err := whoamiJSON(self, caller)
		if err != nil {
			return err
		}
		out.Print(text)
		return nil
	}
	out.Print(whoamiText(self, caller) + "\n")
	return nil
}
