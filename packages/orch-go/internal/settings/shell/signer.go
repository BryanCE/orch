package shell

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

var choiceNotes = map[string]string{
	"orch":  "level 1: orch's own grants, approved by your answer in your own terminal",
	"tpm":   "level 2, recommended: garm with a key in this machine's TPM, unlocked with your PIN; Windows or WSL",
	"pin":   "level 2: garm with its own key, sealed with your PIN; any machine",
	"hello": "level 2: garm with Windows Hello: face, fingerprint or PIN; Windows or WSL",
}

// editSigner picks the signer; a new pick runs on the plain terminal, where garm asks for the PIN.
func editSigner(ctx context.Context, session *Session) error {
	signer := session.Layers.Signer
	if signer == nil {
		message := "orchd did not answer, so the signer cannot be read or set"
		session.Status = &message
		return ReloadRows(session, grantSignerKey)
	}
	choices := []string{Orch}
	for _, kind := range orchd.SignerKindValues {
		choices = append(choices, string(kind))
	}
	shownChoice := string(signer.Shown)
	picked, err := askChoice(ctx, session, choices, &shownChoice, choiceNotes)
	if err != nil {
		return err
	}
	if picked == nil || *picked == shownChoice || !IsSignerChoice(*picked) {
		return ReloadRows(session, grantSignerKey)
	}
	terminal := session.Terminal
	terminal.Write(tui.ExitAltScreen)
	err = terminal.Plain(func() error {
		status, setErr := signer.Set(types.SigningChoice(*picked))
		if setErr == nil {
			session.Status = &status
			setErr = shown(ctx, terminal, fmt.Sprintf("\n✓ %s\n", status))
		}
		if setErr == nil {
			return nil
		}
		message := fmt.Sprintf("%s: %s", grantSignerKey, util.ErrorMessage(setErr))
		session.Status = &message
		return shown(ctx, terminal, fmt.Sprintf("\n✗ %s\n", message))
	})
	terminal.Write(tui.EnterAltScreen)
	if err != nil {
		return err
	}
	return ReloadRows(session, grantSignerKey)
}

// shown leaves the outcome on the plain terminal, beside garm's prompt, until the human goes back.
func shown(ctx context.Context, terminal Terminal, outcome string) error {
	terminal.Write(outcome)
	if err := ctx.Err(); err != nil {
		return err
	}
	terminal.Write("Press enter to go back to orch settings. ")
	for {
		key, err := terminal.ReadKey()
		if err != nil {
			return err
		}
		if key.Name == "return" {
			return nil
		}
	}
}
