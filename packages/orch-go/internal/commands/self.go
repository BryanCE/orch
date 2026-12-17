// The caller, as orchd sees it. A command asks once and reads fields; it never opens the store to learn who it is.
package commands

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DaemonClientOf is the part of the services a command needs to reach orchd.
func DaemonClientOf(services types.Services) types.DaemonClient {
	return types.DaemonClient{Start: services.Start, OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger, Now: services.Now, Getenv: services.Getenv, Environ: services.Environ}
}

// CallerSelf is the caller as orchd sees it.
type CallerSelf = wire.SelfResult

// WhoAmI asks orchd who the caller is. The credential defaults to the caller's own environment.
func WhoAmI(ctx context.Context, out *output.Output, services types.DaemonClient, caller ...*orchd.Caller) (CallerSelf, error) {
	credential := identity.CallerCredential(services.Getenv)
	if len(caller) > 0 && caller[0] != nil {
		credential = *caller[0]
	}
	return ReadRpc(ctx, out, services, wire.SelfCall(wire.SelfParams{Caller: credential}), nil)
}

// CallerInvocation is who the caller is and name's parse of args: the two reads a verb that acts
// for its caller does first.
func CallerInvocation(ctx context.Context, out *output.Output, services types.DaemonClient, name string, args []string) (CallerSelf, cli.Invocation, error) {
	self, err := WhoAmI(ctx, out, services)
	if err != nil {
		return CallerSelf{}, cli.Invocation{}, err
	}
	invocation, err := ParseCommand(name, args)
	return self, invocation, err
}

// RegisterCaller registers the caller when orchd has no row for it, and prints its unleased list.
// A raw terminal registers like a harness session; a spawned agent already has its row.
func RegisterCaller(ctx context.Context, out *output.Output, services types.DaemonClient) error {
	self, err := WhoAmI(ctx, out, services)
	if err != nil {
		return err
	}
	if self.Id.Set {
		return nil
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	registered, err := client.RpcRegisterSession(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, settings.Daemon.RequestTimeoutMS, "", out)
	if err != nil {
		return err
	}
	client.AnnounceUnleasedAgents(registered, out.Print)
	return nil
}

// RegisteredId is the caller's orch id, which RegisterCaller recorded before the command ran.
func RegisteredId(self CallerSelf) (string, error) {
	if !self.Id.Set {
		return "", refusal.Die("orch has no row for this caller; run orch whoami to register it.")
	}
	return self.Id.Value, nil
}

// callerId asks orchd for the caller's orch id.
func callerId(ctx context.Context, out *output.Output, services types.DaemonClient) (string, error) {
	self, err := WhoAmI(ctx, out, services)
	if err != nil {
		return "", err
	}
	return RegisteredId(self)
}

// RefuseNonOperatorOverride refuses an owner-gate override unless the caller is the operator. A spawned agent or a driving session may touch exactly what it holds.
func RefuseNonOperatorOverride(self CallerSelf, flag string) error {
	if string(self.Kind) != "operator" {
		return refusal.Die(flag + " is operator-only: a driving session may only touch agents it holds.")
	}
	return nil
}
