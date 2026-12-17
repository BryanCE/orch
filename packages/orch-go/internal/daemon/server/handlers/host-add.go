package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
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
	if err := authority.RequireOperator(ctx, state.Here, db, params.Caller, hostAdd); err != nil {
		return wire.HostScanResult{}, err
	}
	settings, err := state.Services.GlobalSettings()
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
	if err := authority.RequireOperator(ctx, state.Here, db, params.Caller, hostAdd); err != nil {
		return wire.HostTrustResult{}, err
	}
	settings, err := state.Services.GlobalSettings()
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
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	publicKey, err := hosts.OrchPublicKey(ctx, state.Directory, linksOf(settings), func() string { return hostName(state.Hostname) }, runner)
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	identity, err := state.Here.Identity()
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	step, err := hosts.AuthorizeStep(params.Host, publicKey, orchd.HostId(identity.Id))
	if err != nil {
		return wire.HostKeyResult{}, err
	}
	return wire.HostKeyResult{PublicKey: publicKey, Where: step.Where, Command: step.Command}, nil
}

// linksOf is the link settings of one settings value, as the hosts package reads them.
func linksOf(settings types.OrchSettings) hosts.Links {
	return hosts.Links{
		SshKeygenCommand:  settings.Links.SSHKeygenCommand,
		SshKeyscanCommand: settings.Links.SSHKeyscanCommand,
		ConnectTimeoutS:   settings.Links.ConnectTimeoutS,
	}
}

// sshLinksOf is the ssh settings of one settings value, as the hosts package reads them to connect.
func sshLinksOf(settings types.OrchSettings) hosts.LinkSshSettings {
	return hosts.LinkSshSettings{
		SshCommand:         settings.Links.SSHCommand,
		ConnectTimeoutS:    settings.Links.ConnectTimeoutS,
		KeepaliveIntervalS: settings.Links.KeepaliveIntervalS,
		KeepaliveCount:     settings.Links.KeepaliveCount,
	}
}

// environOf is this process's environment, as a PTY start takes it.
func environOf(environ []string) map[string]*string {
	env := map[string]*string{}
	for _, entry := range environ {
		if name, value, found := strings.Cut(entry, "="); found {
			env[name] = &value
		}
	}
	return env
}

// hostName is the name of this machine.
func hostName(hostname func() (string, error)) string {
	name, err := hostname()
	if err != nil {
		return ""
	}
	return name
}

// loginEnded says why the login's screen ended.
func loginEnded(exit types.PtyExit) string {
	if !exit.Signal.Set {
		return fmt.Sprintf("the login exited with code %d", exit.ExitCode)
	}
	return fmt.Sprintf("the login was ended by signal %d", exit.Signal.Value)
}

// AuthorizeHostHandler starts the login in a PTY held under the caller's key, and streams its
// screen on this connection.
func AuthorizeHostHandler(state *server.DaemonState) func(ctx context.Context, params wire.HostAuthorizeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.HostAuthorizeResult, error) {
	return func(ctx context.Context, params wire.HostAuthorizeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.HostAuthorizeResult, error) {
		if request.Peer.Set {
			return wire.HostAuthorizeResult{}, errors.New("a linked host's orchd never adds a host")
		}
		db := state.Store.Get()
		if err := authority.RequireOperator(ctx, state.Here, db, params.Caller, hostAdd); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		settings, err := state.Services.GlobalSettings()
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		publicKey, err := hosts.OrchPublicKey(ctx, state.Directory, linksOf(settings), func() string { return hostName(state.Hostname) }, run.Exec)
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		identity, err := state.Here.Identity()
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		argv, err := hosts.AuthorizeArgv(state.Directory, params.Host, sshLinksOf(settings), publicKey, orchd.HostId(identity.Id))
		if err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		held := state.Held
		key := params.Key
		if _, err := held.Start(ctx, key, types.HeldStartRequest{
			File: settings.Links.SSHCommand,
			Args: argv,
			Cwd:  shared.HomeDir(state.Getenv),
			Env:  environOf(state.Environ()),
		}); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		login := types.LoginHeldTerminal{ID: types.HeldId(key)}
		ending := &heldScreenEnding{
			Reason: loginEnded,
			// Nobody is left to type into the login once its viewer lets go.
			release: func() {
				if held.Has(login) {
					if err := held.Kill(key); err != nil {
						state.Services.Logger.Warn("host.login-release-failed", orchlog.Text("error", err.Error()))
					}
				}
			},
		}
		if err := attachHeld(held, request.Screens, login, screenSize{Cols: params.Cols, Rows: params.Rows}, settings.Attach.QueueBytes, ending, state.Services.Logger); err != nil {
			return wire.HostAuthorizeResult{}, err
		}
		return wire.HostAuthorizeResult{Ok: true}, nil
	}
}
