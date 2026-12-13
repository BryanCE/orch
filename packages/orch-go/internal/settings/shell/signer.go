package shell

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// signerKinds are the garm signers a person can pick, after orch's own grants.
var signerKinds = []types.SignerKind{types.SignerKindTPM, types.SignerKindPIN, types.SignerKindHello}

var choiceNotes = map[string]string{
	"orch":  "level 1: orch's own grants, approved by your answer in your own terminal",
	"tpm":   "level 2, recommended: garm with a key in this machine's TPM, unlocked with your PIN; Windows or WSL",
	"pin":   "level 2: garm with its own key, sealed with your PIN; any machine",
	"hello": "level 2: garm with Windows Hello: face, fingerprint or PIN; Windows or WSL",
}

// EditSigner picks the signer; a new pick runs on the plain terminal, where garm asks for the PIN.
func EditSigner(ctx context.Context, session *Session) error {
	signer := session.Layers.Signer
	if signer == nil {
		message := "orchd did not answer, so the signer cannot be read or set"
		session.Status = &message
		return ReloadRows(session, GrantSignerKey)
	}
	choices := []string{Orch}
	for _, kind := range signerKinds {
		choices = append(choices, string(kind))
	}
	shownChoice := string(signer.Shown)
	picked, err := AskChoice(ctx, session, choices, &shownChoice, choiceNotes)
	if err != nil {
		return err
	}
	if picked == nil || *picked == shownChoice || !IsSignerChoice(*picked) {
		return ReloadRows(session, GrantSignerKey)
	}
	fmt.Fprint(os.Stdout, tui.ExitAltScreen)
	resume := suspendConsole()
	status, setErr := signer.Set(types.SigningChoice(*picked))
	if setErr == nil {
		session.Status = &status
		setErr = shown(ctx, fmt.Sprintf("\n✓ %s\n", status))
	}
	if setErr != nil {
		message := fmt.Sprintf("%s: %s", GrantSignerKey, util.ErrorMessage(setErr))
		session.Status = &message
		if err := shown(ctx, fmt.Sprintf("\n✗ %s\n", message)); err != nil {
			fmt.Fprint(os.Stdout, tui.EnterAltScreen)
			if resumeErr := resume(); resumeErr != nil {
				return resumeErr
			}
			return err
		}
	}
	fmt.Fprint(os.Stdout, tui.EnterAltScreen)
	if err := resume(); err != nil {
		return err
	}
	return ReloadRows(session, GrantSignerKey)
}

// shown leaves the outcome on the plain terminal, beside garm's prompt, until the human goes back.
func shown(ctx context.Context, outcome string) error {
	if _, err := fmt.Fprint(os.Stdout, outcome); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := fmt.Fprint(os.Stdout, "Press enter to go back to orch settings. "); err != nil {
		return err
	}
	_, err := bufio.NewReader(os.Stdin).ReadString('\n')
	return err
}
