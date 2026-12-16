// Command orch-ding is the worked example for the `command` notify sink. The `sound` sink is the
// same noise with nothing to type; both play through internal/notify.
//
//	orch settings notify add command --command="orch-ding" --only=blocked,error,done
//
// orchd runs it with the notification JSON on stdin and discards its output.
//
// Overrides:
//
//	ORCH_DING_LOG    file to append one "<timestamp> <title>" line to per event
//	ORCH_DING_SOUND  sound file to play instead of the host's default
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const untitled = "orch notification"

// logFileMode is the mode of a ding log this command creates: its owner reads and writes it.
const logFileMode = 0o600

// titleOf is the event's title, or a stand-in when a human ran this with no event to read.
func titleOf(payload string) string {
	if js.Trim(payload) == "" {
		return untitled
	}
	var parsed struct {
		Title string `json:"title"`
	}
	if json.Unmarshal([]byte(payload), &parsed) != nil {
		return untitled
	}
	if js.Trim(parsed.Title) != "" {
		return parsed.Title
	}
	return untitled
}

// readPayload reads the event from stdin. A terminal stdin means nobody piped an event in;
// reading it would hang.
func readPayload() (string, error) {
	if util.IsTerminal(os.Stdin) {
		return "", nil
	}
	payload, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("read event: %w", err)
	}
	return string(payload), nil
}

// appendLine appends one line to the ding log.
func appendLine(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFileMode)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(line); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}

func main() {
	payload, err := readPayload()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
	title := titleOf(payload)
	if log := os.Getenv("ORCH_DING_LOG"); log != "" {
		stamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		if err := appendLine(log, stamp+" "+title+"\n"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(orchd.ExitCodeFailure)
		}
	}
	if util.IsTerminal(os.Stdout) {
		fmt.Printf("ding: %s\n", title)
	}
	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	ringStderr := func(bell string) error {
		_, err := fmt.Fprint(os.Stderr, bell)
		return err
	}
	if _, err := sinks.PlayDing(context.Background(), os.Getenv, exists, run, ringStderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
}
