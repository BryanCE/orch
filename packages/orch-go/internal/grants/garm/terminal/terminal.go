package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const guardCancelled = 3

// RunGuard runs garm's verb as signer, input on its stdin, and returns what it prints.
// It returns an error when it cannot run, when the human did not sign, or when garm refused.
func RunGuard(ctx context.Context, orchDir types.OrchDir, verb string, signer types.GuardSigner, input, binary string, environment []string, stderr io.Writer, runner run.Runner) (string, error) {
	output, err := runner(ctx, run.Command{
		Name:  binary,
		Args:  []string{verb, "--signer", string(signer.Kind), "--key-name", signer.KeyName},
		Input: input,
		Env:   GarmEnv(environment, orchDir),
	})
	if err != nil {
		var commandError *exec.ExitError
		if errors.As(err, &commandError) && stderr != nil {
			_, _ = stderr.Write(commandError.Stderr)
		}
		var exitError interface{ ExitCode() int }
		if errors.As(err, &exitError) && exitError.ExitCode() == guardCancelled {
			return "", errors.New("not approved: you did not sign.")
		}
		if errors.As(err, &exitError) {
			return "", errors.New("garm refused: its reason is above.")
		}
		return "", fmt.Errorf("orch cannot run its garm at %s: %w", binary, err)
	}
	return strings.TrimSpace(string(output)), nil
}
