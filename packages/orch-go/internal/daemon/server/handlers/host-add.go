package handlers

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// hostAdd names what adding a host decides, for the refusal: the human's alone.
const hostAdd = "orch host add, which decides which machines orch may reach,"

// ScanHost fetches the keys a host presents.
func ScanHost(ctx context.Context, state *server.DaemonState, params wire.HostScanParams, runner run.Runner) (wire.HostScanResult, error) {
	db := state.Store.Get()
	if err := authority.RequireOperator(ctx, db, params.Caller, hostAdd); err != nil {
		return wire.HostScanResult{}, err
	}
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return wire.HostScanResult{}, err
	}
	scan, err := hosts.ScanHostKeys(ctx, params.Host, linksOf(settings), runner)
	if err != nil {
		return wire.HostScanResult{}, err
	}
	return wire.HostScanResult{Keys: append([]orchd.HostKey{}, scan.Keys...), Windows: hosts.AnnouncesWindows(scan.Banner)}, nil
}

// TrustHost trusts the keys the human confirmed.
func TrustHost(ctx context.Context, state *server.DaemonState, params wire.HostTrustParams, runner run.Runner) (wire.HostTrustResult, error) {
	db := state.Store.Get()
	if err := authority.RequireOperator(ctx, db, params.Caller, hostAdd); err != nil {
		return wire.HostTrustResult{}, err
	}
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return wire.HostTrustResult{}, err
	}
	if err := hosts.TrustHostKeys(ctx, state.Directory, params.Host, linksOf(settings), params.Keys, runner); err != nil {
		return wire.HostTrustResult{}, err
	}
	return wire.HostTrustResult{Ok: true}, nil
}

// HostKey makes orch's own key and says how to put it in place on the host.
func HostKey(ctx context.Context, state *server.DaemonState, params wire.HostKeyParams, runner run.Runner) (wire.HostKeyResult, error) {
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	publicKey, err := hosts.OrchPublicKey(ctx, state.Directory, linksOf(settings), hostName, runner)
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	identity, err := hosts.HostIdentity()
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	step, err := hosts.AuthorizeStep(params.Host, publicKey, identity.Id)
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	return wire.HostKeyResult{PublicKey: publicKey, Step: step}, nil
}

// linksOf is the link settings of one settings value, as the hosts package reads them.
func linksOf(settings types.OrchSettings) hosts.Links {
	return hosts.Links(settings.Links)
}

// hostName is the name of this machine.
func hostName() string {
	name, err := os.Hostname()
	if err != nil {
		return ""
	}
	return name
}

// loginEnded says why the login's screen ended.
func loginEnded(exit types.PtyExit) string {
	if exit.Signal == nil {
		return fmt.Sprintf("the login exited with code %d", exit.ExitCode)
	}
	return fmt.Sprintf("the login was ended by signal %s", *exit.Signal)
}

// AuthorizeHostHandler starts the login in a PTY held under the caller's key, and streams its
// screen on this connection.
func AuthorizeHostHandler(state *server.DaemonState) func(ctx context.Context, params wire.HostAuthorizeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.HostAuthorizeResult, error) {
	return func(ctx context.Context, params wire.HostAuthorizeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.HostAuthorizeResult, error) {
		if request.Peer != nil {
			return wire.HostAuthorizeResult{}, errors.New("a linked host's orchd never adds a host")
		}
		db := state.Store.Get()
		if err := authority.RequireOperator(ctx, db, params.Caller, hostAdd); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		settings, err := state.Services.Settings.Current()
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		links := linksOf(settings)
		publicKey, err := hosts.OrchPublicKey(ctx, state.Directory, links, hostName, run.Default())
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		identity, err := hosts.HostIdentity()
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		argv, err := hosts.AuthorizeArgv(state.Directory, params.Host, hosts.LinkSshSettings(settings.Links), publicKey, identity.Id)
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		held := state.Held
		key := params.Key
		if err := held.Start(ctx, key, types.PtyStart{
			File: settings.Links.SshCommand,
			Args: argv,
			Cwd:  shared.HomeDir(os.Getenv),
			Env:  os.Environ(),
		}); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		login := types.HeldTerminal{Kind: "login", Id: key}
		ending := &HeldScreenEnding{
			Reason: loginEnded,
			// Nobody is left to type into the login once its viewer lets go.
			Release: func() {
				if held.Has(login) {
					held.Kill(key)
				}
			},
		}
		if err := AttachHeld(held, request.Screens, login, ScreenSize{Cols: params.Cols, Rows: params.Rows}, settings.Attach.QueueBytes, ending); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		return wire.HostAuthorizeResult{Ok: true}, nil
	}
}
