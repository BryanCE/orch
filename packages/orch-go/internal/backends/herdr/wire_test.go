package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
)

func TestHerdrReplyUnwrapsResultEnvelope(t *testing.T) {
	got, err := herdr.HerdrReply([]byte(`{"result":{"shown":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"shown":true}` {
		t.Fatalf("HerdrReply() = %s", got)
	}
}

func TestHerdrReplyPreservesBareReply(t *testing.T) {
	input := []byte(`{"shown":true}`)
	got, err := herdr.HerdrReply(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(input) {
		t.Fatalf("HerdrReply() = %s, want %s", got, input)
	}
}

// wireChecks maps each parity function of the wire script to the check that compares its Go result.

// checkParsedReply compares the parse of a call's first argument with the call's recorded result.

// checkNotificationAnswer compares ReadNotificationAnswer of a call's first argument with the recorded result.
