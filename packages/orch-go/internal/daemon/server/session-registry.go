package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// verifiedProcess is a caller's process, proven where it runs, with its start token.
type verifiedProcess struct {
	Process orchd.HostedProcess `json:"process"`
}

// verifiedSessionProcess verifies a caller's process by the OS here. A CLI only dials its own
// host's orchd, and the other OS side of a box runs its own, so the caller's host is orchd's host.
func verifiedSessionProcess(ctx context.Context, thisHost hosts.Here, db *store.Store, claim orchd.SessionClaim) (verifiedProcess, error) {
	here, err := thisHost.Identity()
	if err != nil {
		return verifiedProcess{}, err
	}
	linkedHosts, err := db.LinkedHosts(ctx)
	if err != nil {
		return verifiedProcess{}, err
	}
	place, err := processplace.PlaceProcess(thisHost, orchd.HostedProcess{Host: here.Id, Pid: claim.Pid}, linkedHosts)
	if err != nil {
		return verifiedProcess{}, err
	}
	switch local := place.(type) {
	case types.LocalProcessPlace:
		startToken, ok := processidentity.OSProbe{}.StartToken(ctx, int(local.Process.Pid))
		if !ok {
			return verifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "session registration could not verify the caller's session process")
		}
		return verifiedProcess{Process: orchd.HostedProcess{Host: here.Id, Pid: local.Process.Pid, StartToken: orchd.Some(startToken)}}, nil
	case types.LinkedProcessPlace:
		return verifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "a session on host "+local.Host.Name+" registers with the orchd on that host, not this one")
	case types.UnreachableProcessPlace:
	}
	return verifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", fmt.Sprintf("host %s is not this machine, so its process %d cannot be verified", here.Name, claim.Pid))
}

type claimedEnvironment struct {
	sessionToken  orchd.Optional[string]
	label         string
	host          orchd.HostIdentity
	plexerID      orchd.Optional[string]
	plexerVersion orchd.Optional[string]
	handle        orchd.Optional[string]
	space         orchd.Optional[string]
}

func claimedEnvironmentFor(claim orchd.SessionClaim, host orchd.HostIdentity, plexer *types.DetectedPlexer) claimedEnvironment {
	environment := claimedEnvironment{host: host}
	if token := claim.SessionToken.Ptr(); token != nil && *token != "" {
		environment.sessionToken = orchd.Some(*token)
	}
	if claim.Label != "" {
		environment.label = strings.TrimSpace(claim.Label)
	}
	if plexer != nil {
		environment.plexerID = orchd.Some(plexer.Plexer)
		if plexer.PlexerVersion.Set {
			version := strings.TrimSpace(plexer.PlexerVersion.Value)
			if version != "" {
				environment.plexerVersion = orchd.Some(version)
			}
		}
		if plexer.Handle.Set {
			handle := strings.TrimSpace(plexer.Handle.Value)
			if handle != "" {
				environment.handle = orchd.Some(handle)
			}
		}
	}
	if claim.Space.Ptr() != nil {
		space := strings.TrimSpace(*claim.Space.Ptr())
		if space != "" {
			environment.space = orchd.Some(space)
		}
	}
	return environment
}

func plexerRegistrationWarning(backends *registry.Registry, plexerID, plexerVersion orchd.Optional[string]) string {
	if !plexerID.Set || !plexerVersion.Set {
		return ""
	}
	backend, found := backends.GetBackend(types.BackendId(plexerID.Value))
	if !found {
		return ""
	}
	role := backend.Roles().VersionInfo
	if role == nil || *role == nil {
		return ""
	}
	rangeValue := (*role).Supported()
	if rangeValue == "" || shared.VersionInRange(plexerVersion.Value, rangeValue) {
		return ""
	}
	return "plexer " + plexerID.Value + " " + plexerVersion.Value + " is older than orch's supported " + rangeValue + "; update " + plexerID.Value
}

type callerFacts struct {
	claim       orchd.SessionClaim
	verified    verifiedProcess
	harness     types.AdapterId
	cwd         string
	environment claimedEnvironment
}

func getCallerFacts(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, claim orchd.SessionClaim, daemonToken string, clock func() time.Time) (callerFacts, error) {
	if claim.Token != daemonToken {
		return callerFacts{}, client.NewRpcError("IDENTITY_REQUIRED", "identity RPC requires the daemon token")
	}
	harness := strings.TrimSpace(claim.Harness)
	cwd := strings.TrimSpace(claim.Cwd)
	if harness == "" || cwd == "" {
		return callerFacts{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "session registration requires the caller's harness and cwd")
	}
	verified, err := verifiedSessionProcess(ctx, thisHost, db, claim)
	if err != nil {
		return callerFacts{}, err
	}
	host, err := thisHost.Identity()
	if err != nil {
		return callerFacts{}, err
	}
	plexer := backends.DetectPlexer(ctx, shared.PlexerEnv(claim.PlexerEnv), clock, run.Exec)
	return callerFacts{claim: claim, verified: verified, harness: types.AdapterId(harness), cwd: cwd, environment: claimedEnvironmentFor(claim, host, plexer)}, nil
}

func enclosingIdentity(ctx context.Context, db *store.Store, id string) (orchd.RegisteredSession, error) {
	row, err := db.AgentByID(ctx, types.AgentId(id))
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	if row == nil {
		return orchd.RegisteredSession{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "agent "+id+" has no row")
	}
	label := row.Name
	if row.Label.Set {
		label = row.Label.Value
	}
	return orchd.RegisteredSession{Id: id, Label: label, Kind: orchd.RegisteredSessionKind("session"), Unleased: []orchd.Orphan{}}, nil
}

// registerSession resolves a caller that registers this session with orchd.
func registerSession(ctx context.Context, state *DaemonState, params orchd.SessionClaim, daemonToken string, logger types.Logger) (orchd.RegisteredSession, error) {
	db := state.Store.Get()
	facts, err := getCallerFacts(ctx, state.Here, state.Backends, db, params, daemonToken, state.Clock)
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	process := facts.verified.Process
	alreadyRegistered, err := db.AgentIDByProcess(ctx, process)
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	startedInside, err := startedInsideOf(ctx, state.Here, db, process, alreadyRegistered == nil)
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	if startedInside.Set && facts.harness == launch.OperatorHarnessId {
		return enclosingIdentity(ctx, db, startedInside.Value)
	}
	label := facts.environment.label
	if label == "" {
		label = fmt.Sprintf("%s session %d", facts.harness, process.Pid)
	}
	input := types.SessionAgentInput{
		Pid: process.Pid, StartToken: process.StartToken.Value, SessionToken: facts.environment.sessionToken,
		HarnessID: facts.harness, Cwd: facts.cwd, Label: label,
		Host: facts.environment.host, PlexerID: facts.environment.plexerID,
		PlexerVersion: facts.environment.plexerVersion, Handle: facts.environment.handle,
		Space: facts.environment.space, SpawnedBy: startedInside, Now: types.Millis(state.Clock()),
	}
	identityResult, err := db.GetOrCreateSessionAgent(ctx, input)
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	if err := registration.PlaceSession(ctx, state.Here, db, identityResult.ID, input); err != nil {
		return orchd.RegisteredSession{}, err
	}
	if identityResult.Repointed && logger != nil {
		logger.Info("session.repointed", orchlog.Text("agentId", string(identityResult.ID)), orchlog.Text("harnessId", string(facts.harness)))
	}
	warning := plexerRegistrationWarning(state.Backends, facts.environment.plexerID, facts.environment.plexerVersion)
	unleased, err := unleasedOrphans(ctx, state, db, alreadyRegistered == nil)
	if err != nil {
		return orchd.RegisteredSession{}, err
	}
	return orchd.RegisteredSession{
		Id: string(identityResult.ID), Label: identityResult.Label, Kind: orchd.RegisteredSessionKindSession,
		RegistrationWarning: warning, Unleased: unleased,
	}, nil
}

// startedInsideOf returns the agent that encloses a process registered for the first time. A process already registered has no enclosing agent to look up.
func startedInsideOf(ctx context.Context, thisHost hosts.Here, db *store.Store, process orchd.HostedProcess, firstTime bool) (orchd.Optional[string], error) {
	if !firstTime {
		return orchd.Optional[string]{}, nil
	}
	return selfid.EnclosingAgent(ctx, thisHost, db, process)
}

// unleasedOrphans lists the orphan agents a session registered for the first time leaves unleased. A session already registered leaves none.
func unleasedOrphans(ctx context.Context, state *DaemonState, db *store.Store, firstTime bool) ([]orchd.Orphan, error) {
	unleased := []orchd.Orphan{}
	if !firstTime {
		return unleased, nil
	}
	orphans, err := authority.OrphanAgents(ctx, state.Liveness, db)
	if err != nil {
		return nil, err
	}
	for _, orphan := range orphans {
		unleased = append(unleased, orchd.Orphan{Id: string(orphan.Id), Name: orphan.Name})
	}
	return unleased, nil
}

// claimIdentity claims the agent identity declared by a caller's session.
func claimIdentity(ctx context.Context, state *DaemonState, params wire.ClaimIdentityParams, daemonToken string) (orchd.ClaimIdentityResult, error) {
	db := state.Store.Get()
	sessionToken := params.SessionToken
	claim := orchd.SessionClaim{
		Cwd: params.Cwd, Harness: params.Harness, Label: params.Label, Pid: params.Pid, PlexerEnv: params.PlexerEnv,
		SessionToken: orchd.PatchSet(sessionToken), Space: params.Space, Token: params.Token,
	}
	facts, err := getCallerFacts(ctx, state.Here, state.Backends, db, claim, daemonToken, state.Clock)
	if err != nil {
		return orchd.ClaimIdentityResult{}, err
	}
	id := params.Id
	if id == "" {
		return orchd.ClaimIdentityResult{}, client.NewRpcError("IDENTITY_REQUIRED", "claim-identity requires an agent id")
	}
	token := facts.environment.sessionToken
	if !token.Set {
		return orchd.ClaimIdentityResult{}, client.NewRpcError("IDENTITY_REQUIRED", "claim-identity requires a session token")
	}
	result, err := db.ClaimAgent(ctx, types.AgentId(id), token.Value, state.Clock().UnixMilli())
	if err != nil {
		return orchd.ClaimIdentityResult{}, err
	}
	if result.Kind == types.ClaimResultRefused {
		if result.Reason == "unknown-agent" {
			return orchd.ClaimIdentityResult{}, client.NewRpcError("UNKNOWN_AGENT", "unknown agent: "+id)
		}
		return orchd.ClaimIdentityResult{}, client.NewRpcError("IDENTITY_REQUIRED", "not the agent")
	}
	return orchd.ClaimIdentityResult{Id: id}, nil
}
