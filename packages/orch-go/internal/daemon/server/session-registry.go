package server

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// VerifiedProcess is a caller's process, proven where it runs, with its start token.
type VerifiedProcess struct {
	Process orchd.HostedProcess `json:"process"`
}

// VerifiedSessionProcess verifies a caller's process by the OS here. A CLI only dials its own
// host's orchd, and the other OS side of a box runs its own, so the caller's host is orchd's host.
func VerifiedSessionProcess(ctx context.Context, orchDir types.OrchDir, claim orchd.SessionClaim) (VerifiedProcess, error) {
	here, err := hosts.HostIdentity()
	if err != nil {
		return VerifiedProcess{}, err
	}
	place, err := processplace.PlaceProcess(ctx, orchDir, orchd.ProcessInstance{Pid: claim.Pid})
	if err != nil {
		return VerifiedProcess{}, err
	}
	switch place.Kind() {
	case types.ProcessPlaceLocal:
		local := place.(types.LocalProcessPlace)
		startToken, ok := processidentity.FreshStartToken(int(local.Process.Pid))
		if !ok {
			return VerifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "session registration could not verify the caller's session process")
		}
		return VerifiedProcess{Process: orchd.HostedProcess{Host: here.Id, Pid: local.Process.Pid, StartToken: &startToken}}, nil
	case types.ProcessPlaceLinked:
		linked := place.(types.LinkedProcessPlace)
		return VerifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "a session on host "+linked.Host.Name+" registers with the orchd on that host, not this one")
	default:
		return VerifiedProcess{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "host "+here.Name+" is not this machine, so its process cannot be verified")
	}
}

type claimedEnvironment struct {
	sessionToken  *string
	label         string
	host          orchd.HostIdentity
	plexerID      *string
	plexerVersion *string
	handle        *string
	space         *string
}

func claimedEnvironmentFor(claim orchd.SessionClaim, host orchd.HostIdentity, plexer *orchd.DetectedPlexer) claimedEnvironment {
	environment := claimedEnvironment{host: host}
	if claim.SessionToken != nil && *claim.SessionToken != "" {
		environment.sessionToken = claim.SessionToken
	}
	if claim.Label != nil {
		environment.label = strings.TrimSpace(*claim.Label)
	}
	if plexer != nil {
		environment.plexerID = &plexer.Plexer
		if plexer.PlexerVersion != nil {
			version := strings.TrimSpace(*plexer.PlexerVersion)
			if version != "" {
				environment.plexerVersion = &version
			}
		}
		if plexer.Handle != nil {
			handle := strings.TrimSpace(*plexer.Handle)
			if handle != "" {
				environment.handle = &handle
			}
		}
	}
	if claim.Space != nil {
		space := strings.TrimSpace(*claim.Space)
		if space != "" {
			environment.space = &space
		}
	}
	return environment
}

func plexerRegistrationWarning(plexerID, plexerVersion *string) *string {
	if plexerID == nil || plexerVersion == nil {
		return nil
	}
	backend := registry.GetBackend(*plexerID)
	if backend == nil || backend.VersionInfo() == nil {
		return nil
	}
	rangeValue := backend.VersionInfo().Supported()
	if rangeValue == "" || shared.VersionInRange(*plexerVersion, rangeValue) {
		return nil
	}
	warning := "plexer " + *plexerID + " " + *plexerVersion + " is older than orch's supported " + rangeValue + "; update " + *plexerID
	return &warning
}

type callerFacts struct {
	claim       orchd.SessionClaim
	verified    VerifiedProcess
	harness     string
	cwd         string
	environment claimedEnvironment
}

func getCallerFacts(ctx context.Context, orchDir types.OrchDir, claim orchd.SessionClaim, daemonToken string) (callerFacts, error) {
	if claim.Token != daemonToken {
		return callerFacts{}, client.NewRpcError("IDENTITY_REQUIRED", "identity RPC requires the daemon token")
	}
	harness := strings.TrimSpace(claim.Harness)
	cwd := strings.TrimSpace(claim.Cwd)
	if harness == "" || cwd == "" {
		return callerFacts{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "session registration requires the caller's harness and cwd")
	}
	verified, err := VerifiedSessionProcess(ctx, orchDir, claim)
	if err != nil {
		return callerFacts{}, err
	}
	host, err := hosts.HostIdentity()
	if err != nil {
		return callerFacts{}, err
	}
	plexer := registry.DetectPlexer(claim.PlexerEnv)
	return callerFacts{claim: claim, verified: verified, harness: harness, cwd: cwd, environment: claimedEnvironmentFor(claim, host, plexer)}, nil
}

func enclosingIdentity(ctx context.Context, db *store.Store, id string) (orchd.RegisterSessionResponse, error) {
	row, err := db.AgentById(ctx, id)
	if err != nil {
		return orchd.RegisterSessionResponse{}, err
	}
	if row == nil {
		return orchd.RegisterSessionResponse{}, client.NewRpcError("IDENTITY_UNAVAILABLE", "agent "+id+" has no row")
	}
	label := row.Name
	if row.Label != nil {
		label = *row.Label
	}
	return orchd.RegisterSessionResponse{Id: id, Label: label, Kind: "session", Unleased: []orchd.UnleasedAgent{}}, nil
}

// RegisterSession resolves a caller that registers this session with orchd.
func RegisterSession(ctx context.Context, state *DaemonState, params orchd.SessionClaim, daemonToken string, logger types.Logger) (orchd.RegisterSessionResponse, error) {
	orchDir := state.Directory
	facts, err := getCallerFacts(ctx, orchDir, params, daemonToken)
	if err != nil {
		return orchd.RegisterSessionResponse{}, err
	}
	process := facts.verified.Process
	alreadyRegistered, err := state.Store.Get().AgentIdByProcess(ctx, process)
	if err != nil {
		return orchd.RegisterSessionResponse{}, err
	}
	var startedInside *string
	if alreadyRegistered == nil {
		startedInside, err = identity.EnclosingAgent(ctx, state.Store.Get(), process)
		if err != nil {
			return orchd.RegisterSessionResponse{}, err
		}
	}
	if startedInside != nil && facts.harness == identity.OperatorHarnessID {
		return enclosingIdentity(ctx, state.Store.Get(), *startedInside)
	}
	input := store.SessionAgentInput{
		Pid: process.Pid, StartToken: *process.StartToken, SessionToken: facts.environment.sessionToken,
		HarnessID: facts.harness, Cwd: facts.cwd, Label: facts.environment.label,
		Host: facts.environment.host, PlexerID: facts.environment.plexerID,
		PlexerVersion: facts.environment.plexerVersion, Handle: facts.environment.handle,
		Space: facts.environment.space, SpawnedBy: startedInside,
	}
	identityResult, err := state.Store.Get().GetOrCreateSessionAgent(ctx, input)
	if err != nil {
		return orchd.RegisterSessionResponse{}, err
	}
	if err := state.Store.Get().PlaceSession(ctx, identityResult.Id, input); err != nil {
		return orchd.RegisterSessionResponse{}, err
	}
	if identityResult.Repointed && logger != nil {
		logger.Info("session.repointed", map[string]types.LogValue{"agentId": mustJSON(identityResult.Id), "harnessId": mustJSON(facts.harness)}, nil)
	}
	warning := plexerRegistrationWarning(facts.environment.plexerID, facts.environment.plexerVersion)
	unleased := []orchd.UnleasedAgent{}
	if alreadyRegistered == nil {
		unleased, err = policy.OrphanAgents(ctx, state.Store.Get(), orchDir)
		if err != nil {
			return orchd.RegisterSessionResponse{}, err
		}
	}
	response := orchd.RegisterSessionResponse{Id: identityResult.Id, Label: identityResult.Label, Kind: identityResult.Kind, Unleased: unleased}
	if warning != nil {
		response.RegistrationWarning = warning
	}
	return response, nil
}

// ClaimIdentity claims the agent identity declared by a caller's session.
func ClaimIdentity(ctx context.Context, state *DaemonState, params orchd.ClaimIdentityParams, daemonToken string) (orchd.ClaimIdentityResponse, error) {
	claim := params.SessionClaim
	facts, err := getCallerFacts(ctx, state.Directory, claim, daemonToken)
	if err != nil {
		return orchd.ClaimIdentityResponse{}, err
	}
	id := params.Id
	if id == "" {
		return orchd.ClaimIdentityResponse{}, client.NewRpcError("IDENTITY_REQUIRED", "claim-identity requires an agent id")
	}
	token := facts.environment.sessionToken
	if token == nil {
		return orchd.ClaimIdentityResponse{}, client.NewRpcError("IDENTITY_REQUIRED", "claim-identity requires a session token")
	}
	result, err := state.Store.Get().ClaimAgent(ctx, id, *token)
	if err != nil {
		return orchd.ClaimIdentityResponse{}, err
	}
	if result.Kind == "refused" {
		if result.Reason == "unknown-agent" {
			return orchd.ClaimIdentityResponse{}, client.NewRpcError("UNKNOWN_AGENT", "unknown agent: "+id)
		}
		return orchd.ClaimIdentityResponse{}, client.NewRpcError("IDENTITY_REQUIRED", "not the agent")
	}
	return orchd.ClaimIdentityResponse{Id: id}, nil
}

func mustJSON(value string) types.LogValue {
	return types.LogValue(`"` + strings.ReplaceAll(value, `"`, `\"`) + `"`)
}
