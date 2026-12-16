package herdr_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHerdrCliCachesListAndMaps(t *testing.T) {
	now := time.Unix(100, 0)
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte(`{"agents":[{"pane_id":"p1","name":"worker"},{"pane_id":"","name":"ignored"}]}`), nil
	}}
	cli := herdr.CreateHerdrCli(context.Background(), recorder.Run, func() time.Time { return now }, func(types.ToolExecRecord) {})
	got, err := cli.Names()
	if err != nil {
		t.Fatal(err)
	}
	if got["p1"] != "worker" || len(got) != 1 {
		t.Fatalf("Names() = %#v", got)
	}
	if _, err := cli.Names(); err != nil {
		t.Fatal(err)
	}
	if len(recorder.Calls) != 1 {
		t.Fatalf("runner calls = %d, want 1", len(recorder.Calls))
	}
}

func TestHerdrCliStartArguments(t *testing.T) {
	recorder := &run.Recorder{}
	cli := herdr.CreateHerdrCli(context.Background(), recorder.Run, time.Now, func(types.ToolExecRecord) {})
	if err := cli.StartAgent([]string{"agent", "start"}, []string{"--label", "x"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"agent", "start", "--timeout", "30000", "--", "--label", "x"}
	got, err := json.Marshal(recorder.Calls[0].Args)
	if err != nil {
		t.Fatal(err)
	}
	encodedWant, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(encodedWant) {
		t.Fatalf("args = %s, want %s", got, encodedWant)
	}
}

func TestHerdrCliErrorsAndSchema(t *testing.T) {
	failure := errors.New("failed")
	cli := herdr.NewHerdrCli(context.Background(), func(_ context.Context, _ string, _ []string, _ types.ExecFileSyncOptionsWithStringEncoding, _ types.RetryPolicy) (string, error) {
		return "", failure
	}, time.Now)
	if _, err := cli.Answer([]string{"pane", "list"}, nil); err == nil {
		t.Fatal("Answer() succeeded")
	}
	validating := herdr.NewHerdrCli(context.Background(), func(_ context.Context, _ string, _ []string, _ types.ExecFileSyncOptionsWithStringEncoding, _ types.RetryPolicy) (string, error) {
		return `{"result":{"ok":true}}`, nil
	}, time.Now)
	got, err := backends.ReadCliJSON(validating.JSON, "herdr", []string{"x"}, func(value json.RawMessage) (map[string]bool, error) {
		var result map[string]bool
		if err := json.Unmarshal(value, &result); err != nil {
			return nil, err
		}
		return result, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"ok":true}` {
		t.Fatalf("JSON() = %s", encoded)
	}
}
