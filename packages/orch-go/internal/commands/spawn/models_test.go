package spawn

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestRefuseModelChange(t *testing.T) {
	launched := "m1"
	if err := RefuseModelChange("claude", admittedModel{TakesModel: true}, orchd.Some(launched), "m2"); err != nil {
		t.Fatalf("a harness that takes a model is never refused: %v", err)
	}
	if err := RefuseModelChange("claude", admittedModel{}, orchd.Optional[string]{}, "m2"); err != nil {
		t.Fatalf("no launched model is never refused: %v", err)
	}
	if err := RefuseModelChange("claude", admittedModel{}, orchd.Some(launched), "m1"); err != nil {
		t.Fatalf("the same model is never refused: %v", err)
	}
	err := RefuseModelChange("claude", admittedModel{}, orchd.Some(launched), "m2")
	want := "claude cannot change a running session's model (m1); spawn a new agent on m2"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
}
