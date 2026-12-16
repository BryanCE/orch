package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

func TestCatalogueExecuteBuildsCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte("models\n"), nil
	}}
	stdin := "request"
	catalogue := &adapters.XmodelCatalogue{deps: adapters.CatalogueDependencies{Runner: recorder.Run}}
	got, err := catalogue.execute(context.Background(), adapters.XcatalogueQuery{
		bin: "harness", argv: []string{"models", "--json"}, stdin: orchd.Some(stdin),
	})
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
	catalogue := &adapters.XmodelCatalogue{deps: adapters.CatalogueDependencies{
		Runner: recorder.Run,
		sleep:  func(context.Context, time.Duration) error { return nil },
	}}
	got, err := catalogue.retry(context.Background(), adapters.XcatalogueQuery{bin: "harness"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "available" || attempts != 2 {
		t.Fatalf("retry = %q after %d attempts", got, attempts)
	}
}
