// The caller, as orchd sees it. A command asks once and reads fields; it never opens the store to learn who it is.
package commands

import (
	"context"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// WriteStdout writes text to Stdout.
func WriteStdout(text string) { _, _ = io.WriteString(Stdout, text) }

// DaemonClientOf is the part of the services a command needs to reach orchd.
func DaemonClientOf(services types.Services) types.DaemonClient {
	return types.DaemonClient{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}
}

// JsNumber is Number(text): the number the text spells, and false when it is NaN.
func JsNumber(text string) (float64, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, true
	}
	if len(trimmed) > 2 && trimmed[0] == '0' {
		base := 0
		switch trimmed[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			parsed, err := strconv.ParseUint(trimmed[2:], base, 64)
			if err != nil {
				return 0, false
			}
			return float64(parsed), true
		}
	}
	switch trimmed {
	case "Infinity", "+Infinity":
		return math.Inf(1), true
	case "-Infinity":
		return math.Inf(-1), true
	}
	if strings.ContainsAny(strings.ToLower(trimmed), "nixp_") {
		return 0, false
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		if numError, ok := err.(*strconv.NumError); ok && numError.Err == strconv.ErrRange {
			return parsed, true
		}
		return 0, false
	}
	return parsed, true
}

// IsSafeInteger is Number.isSafeInteger.
func IsSafeInteger(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value) && math.Trunc(value) == value && math.Abs(value) <= 9007199254740991
}

// CallerSelf is the caller as orchd sees it.
type CallerSelf = wire.SelfResult

// WhoAmI asks orchd who the caller is. The credential defaults to the caller's own environment.
func WhoAmI(ctx context.Context, services types.DaemonClient, caller ...*identity.CallerCredentialData) (CallerSelf, error) {
	credential := identity.CallerCredential(os.Getenv)
	if len(caller) > 0 && caller[0] != nil {
		credential = *caller[0]
	}
	return ReadRpc[CallerSelf](ctx, services, "self", map[string]any{"caller": credential}, nil)
}

// CallerInvocation is who the caller is and name's parse of args: the two reads a verb that acts
// for its caller does first.
func CallerInvocation(ctx context.Context, services types.DaemonClient, name string, args []string) (CallerSelf, cli.Invocation, error) {
	self, err := WhoAmI(ctx, services)
	if err != nil {
		return CallerSelf{}, cli.Invocation{}, err
	}
	invocation, err := ParseCommand(name, args)
	return self, invocation, err
}

// RegisterCaller registers the caller when orchd has no row for it, and prints its unleased list.
// A raw terminal registers like a harness session; a spawned agent already has its row.
func RegisterCaller(ctx context.Context, services types.DaemonClient) error {
	self, err := WhoAmI(ctx, services)
	if err != nil {
		return err
	}
	if self.Id != nil {
		return nil
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	registered, err := client.RpcRegisterSession(ctx, os.Getenv, services.OrchDir, services.Logger, settings.Daemon.RequestTimeoutMS, nil, Stdout)
	if err != nil {
		return err
	}
	client.AnnounceUnleasedAgents(registered, WriteStdout)
	return nil
}

// RegisteredId is the caller's orch id, which RegisterCaller recorded before the command ran.
func RegisteredId(self CallerSelf) (string, error) {
	if self.Id == nil {
		return "", Die("orch has no row for this caller; run orch whoami to register it.")
	}
	return *self.Id, nil
}

// CallerId asks orchd for the caller's orch id.
func CallerId(ctx context.Context, services types.DaemonClient) (string, error) {
	self, err := WhoAmI(ctx, services)
	if err != nil {
		return "", err
	}
	return RegisteredId(self)
}

// RefuseNonOperatorOverride refuses an owner-gate override unless the caller is the operator. A spawned agent or a driving session may touch exactly what it holds.
func RefuseNonOperatorOverride(self CallerSelf, flag string) error {
	if string(self.Kind) != "operator" {
		return Die(flag + " is operator-only: a driving session may only touch agents it holds.")
	}
	return nil
}
