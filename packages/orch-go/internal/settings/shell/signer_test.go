package shell

import "testing"

func TestChoiceNotesCoverEverySigner(t *testing.T) {
	for _, choice := range []string{Orch, "tpm", "pin", "hello"} {
		if choiceNotes[SignerChoice(choice)] == "" {
			t.Errorf("no note for signer %q", choice)
		}
	}
}
