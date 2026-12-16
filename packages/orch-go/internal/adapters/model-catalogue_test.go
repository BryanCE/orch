package adapters_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCatalogueExecuteBuildsCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte("models\n"), nil
	}}
	stdin := "request"
	catalogue := adapters.CreateModelCatalogue(context.Background(), types.OrchDir(""), adapters.CatalogueDependencies{Runner: recorder.Run, Now: time.Now})
	got, err := catalogue.Execute(context.Background(), catalogue.Query("harness", []string{"models", "--json"}, orchd.Some(stdin)))
	if err != nil {
		t.Fatal(err)
	}
	if got != "models\n" {
		t.Fatalf("output = %q", got)
	}
	want := []run.Recorded{{Name: "harness", Args: []string{"models", "--json"}, Input: "request"}}
	if !reflect.DeepEqual(recorder.Calls, want) {
		t.Fatalf("commands = %#v, want %#v", recorder.Calls, want)
	}
}

func TestCatalogueRetryReattempts(t *testing.T) {
	attempts := 0
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("not ready")
		}
		return []byte("available"), nil
	}}
	deps := adapters.WithCatalogueSleep(adapters.CatalogueDependencies{Runner: recorder.Run, Now: time.Now}, func(context.Context, time.Duration) error { return nil })
	catalogue := adapters.CreateModelCatalogue(context.Background(), types.OrchDir(""), deps)
	got, err := catalogue.Retry(context.Background(), catalogue.Query("harness", nil, orchd.Optional[string]{}))
	if err != nil {
		t.Fatal(err)
	}
	if got != "available" || attempts != 2 {
		t.Fatalf("retry = %q after %d attempts", got, attempts)
	}
}
