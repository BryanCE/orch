package index_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdReviewParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/review.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "reviews" || caseIndex == 3 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"reviews":[]}`}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			err := index.CmdReview(t.Context(), services, args)
			commands.Stdout = previous
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			result := struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output.String(), Sent: fake.Sent()}
			parity.Same(t, call, result)
		})
	}
}
