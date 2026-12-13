package shell

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRunSettingsEditorLoop(t *testing.T) {
	ctx := context.Background()
	var outcomes = []string{"again", "open", "quit"}
	var events []string
	browse := func(context.Context) (string, error) {
		outcome := outcomes[0]
		outcomes = outcomes[1:]
		events = append(events, "browse:"+outcome)
		return outcome, nil
	}
	err := runSettingsEditorLoop(ctx, func() bool { return false }, browse, func(context.Context) error {
		events = append(events, "edit")
		return nil
	})
	if err != nil {
		t.Fatalf("runSettingsEditorLoop() error = %v", err)
	}
	want := []string{"browse:again", "browse:open", "edit", "browse:quit"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestSuspendConsoleOutsideTheEditorDoesNothing(t *testing.T) {
	previous := Console
	defer func() { Console = previous }()
	Console = nil
	if err := suspendConsole()(); err != nil || Console != nil {
		t.Fatalf("resume = %v, console %v", err, Console)
	}
}

func TestRunSettingsEditorLoopPropagatesErrors(t *testing.T) {
	want := errors.New("browse failed")
	got := runSettingsEditorLoop(context.Background(), func() bool { return false }, func(context.Context) (string, error) {
		return "", want
	}, func(context.Context) error { t.Fatal("edit ran after browse error"); return nil })
	if got != want {
		t.Fatalf("runSettingsEditorLoop() error = %v, want %v", got, want)
	}
}
