package adapters

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCatalogueExecuteBuildsCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte("models\n"), nil
	}}
	stdin := "request"
	catalogue := &modelCatalogue{deps: CatalogueDependencies{Runner: recorder.Run}}
	got, err := catalogue.execute(context.Background(), catalogueQuery{
		bin: "harness", argv: []string{"models", "--json"}, stdin: types.Null[string]{Set: true, Value: stdin},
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
	catalogue := &modelCatalogue{deps: CatalogueDependencies{
		Runner: recorder.Run,
		Sleep:  func(context.Context, time.Duration) error { return nil },
	}}
	got, err := catalogue.retry(context.Background(), catalogueQuery{bin: "harness"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "available" || attempts != 2 {
		t.Fatalf("retry = %q after %d attempts", got, attempts)
	}
}

func TestSameStringPointer(t *testing.T) {
	left := "binary@1"
	right := "binary@1"
	other := "binary@2"
	cases := []struct {
		left, right *string
		want        bool
	}{
		{nil, nil, true},
		{&left, &right, true},
		{&left, &other, false},
		{nil, &left, false},
	}
	for _, test := range cases {
		if got := js.SameOptional(test.left, test.right); got != test.want {
			t.Errorf("SameOptional(%v, %v) = %v, want %v", test.left, test.right, got, test.want)
		}
	}
}
