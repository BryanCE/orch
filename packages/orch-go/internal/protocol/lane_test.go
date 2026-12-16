package protocol_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"testing"
)

func TestParseLane(t *testing.T) {
	for _, text := range []string{"build", "two words", "a", "x-y_z"} {
		lane, ok := protocol.ParseLane(text)
		if !ok || string(lane) != text {
			t.Fatalf("protocol.ParseLane(%q) = %q, %v", text, lane, ok)
		}
	}
	for _, text := range []string{"", " ", " lead", "trail ", "a\nb", "\tx"} {
		if _, ok := protocol.ParseLane(text); ok {
			t.Fatalf("protocol.ParseLane(%q) accepted", text)
		}
	}
}
