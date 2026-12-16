package shell

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const orchNote = "level 1: orch's own grants, approved by your answer in your own terminal"

// signerNote is the line shown beside a garm signer in the picker.
func signerNote(kind orchd.SignerKind) string {
	switch kind {
	case orchd.SignerKindTpm:
		return "level 2, recommended: garm with a key in this machine's TPM, unlocked with your PIN; Windows or WSL"
	case orchd.SignerKindPin:
		return "level 2: garm with its own key, sealed with your PIN; any machine"
	case orchd.SignerKindHello:
		return "level 2: garm with Windows Hello: face, fingerprint or PIN; Windows or WSL"
	}
	return ""
}

// editSigner picks the signer; a new pick runs on the plain terminal, where garm asks for the PIN.
func editSigner(ctx context.Context, session *session) error {
	signer := session.Layers.Signer
	if signer == nil {
		message := "orchd did not answer, so the signer cannot be read or set"
		session.Status = orchd.Some(message)
		return reloadRows(session, grantSignerKey)
	}
	choices := []string{orch}
	notes := map[string]string{orch: orchNote}
	for _, kind := range orchd.SignerKindValues {
		choices = append(choices, string(kind))
		notes[string(kind)] = signerNote(kind)
	}
	shownChoice := string(signer.Shown)
	picked, err := askChoice(ctx, session, choices, &shownChoice, notes)
	if err != nil {
		return err
	}
	if picked == nil || *picked == shownChoice || !isSignerChoice(*picked) {
		return reloadRows(session, grantSignerKey)
	}
	terminal := session.Terminal
	terminal.Write(tui.ExitAltScreen)
	err = terminal.Plain(func() error {
		status, setErr := signer.Set(types.SigningChoice(*picked))
		if setErr == nil {
			session.Status = orchd.Some(status)
			setErr = shown(ctx, terminal, fmt.Sprintf("\n✓ %s\n", status))
		}
		if setErr == nil {
			return nil
		}
		message := fmt.Sprintf("%s: %s", grantSignerKey, setErr.Error())
		session.Status = orchd.Some(message)
		return shown(ctx, terminal, fmt.Sprintf("\n✗ %s\n", message))
	})
	terminal.Write(tui.EnterAltScreen)
	if err != nil {
		return err
	}
	return reloadRows(session, grantSignerKey)
}

// shown leaves the outcome on the plain terminal, beside garm's prompt, until the human goes back.
func shown(ctx context.Context, terminal terminal, outcome string) error {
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
