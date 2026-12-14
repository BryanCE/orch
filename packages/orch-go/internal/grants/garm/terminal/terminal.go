package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const guardCancelled = 3

// RunGuard runs garm's verb as signer, input on its stdin, and returns what it prints. garm's
// standard error goes to stderr as it runs. It returns an error when it cannot run, when the human
// did not sign, or when garm refused.
func RunGuard(ctx context.Context, orchDir types.OrchDir, verb string, signer types.GuardSigner, input, binary string, environment []string, stderr io.Writer, runner run.Runner) (string, error) {
	output, err := runner(ctx, run.Command{
		Name:   binary,
		Args:   []string{verb, "--signer", string(signer.Kind), "--key-name", signer.KeyName},
		Input:  input,
		Env:    GarmEnv(environment, orchDir),
		Stderr: stderr,
	})
	if err != nil {
		var exitError interface{ ExitCode() int }
		if errors.As(err, &exitError) && exitError.ExitCode() == guardCancelled {
			return "", errors.New("not approved: you did not sign.")
		}
		if errors.As(err, &exitError) {
			return "", errors.New("garm refused: its reason is above.")
		}
		return "", fmt.Errorf("orch cannot run its garm at %s: %w", binary, err)
	}
	return js.Trim(string(output)), nil
}
