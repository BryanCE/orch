package dispatch_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRunAdapterCommandRunsArgvAndStdin(t *testing.T) {
	recorder := &run.Recorder{}
	stdin := "hello"
	err := dispatch.RunAdapterCommand(context.Background(), types.AdapterCommand{Argv: []string{"tool", "--flag", "x"}, Stdin: orchd.Some(stdin)}, 1000, recorder.Run)
	if err != nil {
		t.Fatalf("runAdapterCommand: %v", err)
	}
	if len(recorder.Calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(recorder.Calls))
	}
	call := recorder.Calls[0]
	if call.Name != "tool" || len(call.Args) != 2 || call.Args[0] != "--flag" || call.Args[1] != "x" || call.Input != "hello" {
		t.Fatalf("call = %+v", call)
	}
}

func TestRunAdapterCommandRefusesAnEmptyCommand(t *testing.T) {
	recorder := &run.Recorder{}
	err := dispatch.RunAdapterCommand(context.Background(), types.AdapterCommand{Argv: []string{}}, 1000, recorder.Run)
	if err == nil || err.Error() != "adapter returned an empty command" {
		t.Fatalf("err = %v", err)
	}
	if len(recorder.Calls) != 0 {
		t.Fatalf("an empty command ran something: %+v", recorder.Calls)
	}
}

func TestRunAdapterCommandNamesTheBinaryOnFailure(t *testing.T) {
	failing := func(context.Context, run.Command) ([]byte, error) { return nil, errors.New("exit status 2") }
	err := dispatch.RunAdapterCommand(context.Background(), types.AdapterCommand{Argv: []string{"tool"}}, 1000, failing)
	if err == nil || err.Error() != "tool failed: exit status 2" {
		t.Fatalf("err = %v", err)
	}
}

func TestBridgeDeliveryCarriesTheIdAndMessage(t *testing.T) {
	delivery, err := dispatch.BridgeDelivery("d1", orchd.BridgeMessageMessage{Action: orchd.BridgeMessageMessageActionMessage, Text: "hi"}, (*orchd.BridgeMessage).FromBridgeMessageMessage)
	if err != nil {
		t.Fatalf("bridgeDelivery: %v", err)
	}
	if delivery.Id != "d1" {
		t.Fatalf("id = %q", delivery.Id)
	}
}

func TestAnswerAndInvokeOutcomes(t *testing.T) {
	got := dispatch.Answer("not-asking", "x is not asking a question")
	if got.Reason != "not-asking" || got.Text != "x is not asking a question" {
		t.Fatalf("answer = %+v", got)
	}
	sent := dispatch.Invoke(types.ControlAckEcho)
	if sent.Ack != types.ControlAckEcho {
		t.Fatalf("invoke = %+v", sent)
	}
}
