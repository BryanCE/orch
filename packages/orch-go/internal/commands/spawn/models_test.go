package spawn

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRefuseModelChange(t *testing.T) {
	launched := "m1"
	if err := RefuseModelChange("claude", AdmittedModel{TakesModel: true}, &launched, "m2"); err != nil {
		t.Fatalf("a harness that takes a model is never refused: %v", err)
	}
	if err := RefuseModelChange("claude", AdmittedModel{}, nil, "m2"); err != nil {
		t.Fatalf("no launched model is never refused: %v", err)
	}
	if err := RefuseModelChange("claude", AdmittedModel{}, &launched, "m1"); err != nil {
		t.Fatalf("the same model is never refused: %v", err)
	}
	err := RefuseModelChange("claude", AdmittedModel{}, &launched, "m2")
	want := "claude cannot change a running session's model (m1); spawn a new agent on m2"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
}

func TestModelPinRetryPolicy(t *testing.T) {
	var policy types.RetryPolicy = modelPinRetry
	if policy.Attempts != 5 || policy.DelayMs != 200 || policy.Backoff != 2 {
		t.Fatalf("got %+v", modelPinRetry)
	}
}
