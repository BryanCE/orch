// `orch whoami`: everything orchd holds for the caller, beside what the caller sent. Registers nothing.
package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func orNone(value *string) string {
	if value == nil {
		return "none"
	}
	return *value
}

func orDefault(value *string) string {
	if value == nil {
		return "default"
	}
	return *value
}

func timestamp(at float64) string { return format.FormatTimestamp(at, "second") }

// callerWords says what kind of caller orchd sees, in words.
func callerWords(self CallerSelf, caller identity.CallerCredentialData) string {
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
		ID          string `json:"id"`
		RootAgentID string `json:"rootAgentId"`
	}{ID: view.Id, RootAgentID: view.RootAgentId})
}

// rowLines is the row: identity, provenance, lease, environment, tuning, ending.
func rowLines(self CallerSelf, view orchd.AgentView) []string {
	environment := view.Environment
	heldBy := "nobody"
	if view.HeldBy != nil {
		heldBy = view.HeldBy.OrchId + " since " + timestamp(view.HeldBy.Since)
	}
	spawnedBy := "nobody"
	if view.SpawnedByName != nil {
		spawnedBy = *view.SpawnedByName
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
	if view.EndedAt != nil {
		lines = append(lines, "ended "+timestamp(*view.EndedAt))
	}
	return lines
}

// storedLines say what orchd stored at registration: the process it keys liveness on, the session token.
func storedLines(stored CallerStored) []string {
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
	if stored.ClaimedAt != nil {
		claimed = timestamp(*stored.ClaimedAt)
	}
	return []string{processLine, fmt.Sprintf("stored session token %s, claimed %s", orNone(stored.SessionToken), claimed)}
}

// sentLines are the credential this command sent: process, harness marker, launch id.
func sentLines(caller identity.CallerCredentialData) []string {
	session := caller.Session
	lines := []string{fmt.Sprintf("sent process %d", caller.Pid)}
	if session == nil {
		lines = append(lines, "sent no harness marker")
	} else {
		sessionPid := "none"
		if session.Pid != nil {
			sessionPid = fmt.Sprint(*session.Pid)
		}
		lines = append(lines, fmt.Sprintf("sent harness marker %s, session id %s, session pid %s", session.HarnessId, orNone(session.SessionId), sessionPid))
	}
	if caller.Launch != nil {
		lines = append(lines, "sent launch credential "+*caller.Launch)
	}
	return lines
}

// mismatchLines say where the stored row and this caller disagree: the sign of a row filed under the wrong process.
func mismatchLines(view orchd.AgentView, stored CallerStored, caller identity.CallerCredentialData) []string {
	sentHarness := launch.OperatorHarnessId
	if caller.Session != nil {
		sentHarness = caller.Session.HarnessId
	}
	lines := []string{}
	if view.HarnessId != sentHarness {
		lines = append(lines, fmt.Sprintf("warning: the row's harness is %s, but this caller is %s", view.HarnessId, sentHarness))
	}
	if stored.Process != nil && int(stored.Process.Pid) != caller.Pid {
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

func whoamiText(self CallerSelf, caller identity.CallerCredentialData) string {
	view := self.View
	if view == nil || self.Stored == nil {
		return strings.Join(append([]string{fmt.Sprintf("You are %s. orch has no row for this caller.", callerWords(self, caller))}, indented(sentLines(caller))...), "\n")
	}
	details := append(append(rowLines(self, *view), storedLines(*self.Stored)...), sentLines(caller)...)
	lines := append([]string{fmt.Sprintf("You are %s (%s), %s.", view.Name, view.Id, callerWords(self, caller))}, indented(details)...)
	return strings.Join(append(lines, mismatchLines(*view, *self.Stored, caller)...), "\n")
}

func whoamiJSON(self CallerSelf, caller identity.CallerCredentialData) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(struct {
		Caller identity.CallerCredentialData `json:"caller"`
		Self   CallerSelf                    `json:"self"`
	}{Caller: caller, Self: self}); err != nil {
		return "", err
	}
	return out.String(), nil
}

// DaemonClientOf is what a command that holds all the services needs to reach orchd.
func DaemonClientOf(services types.Services) types.DaemonClient {
	return types.DaemonClient{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}
}

// CmdWhoami prints who orchd sees as the caller of this terminal.
func CmdWhoami(ctx context.Context, services types.Services, args []string) error {
	invocation, err := ParseCommand("whoami", args)
	if err != nil {
		return err
	}
	caller := identity.CallerCredential(os.Getenv)
	self, err := WhoAmI(ctx, DaemonClientOf(services), &caller)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		text, err := whoamiJSON(self, caller)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(os.Stdout, text)
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, whoamiText(self, caller))
	return err
}
