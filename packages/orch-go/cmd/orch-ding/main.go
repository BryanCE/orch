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
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
)

const untitled = "orch notification"

// logFileMode is the mode of a ding log this command creates: its owner reads and writes it.
const logFileMode = 0o600

// titleOf is the event's title, or a stand-in when a human ran this with no event to read.
func titleOf(payload string) string {
	if strings.TrimSpace(payload) == "" {
		return untitled
	}
	var parsed map[string]any
	if json.Unmarshal([]byte(payload), &parsed) != nil {
		return untitled
	}
	if title, ok := parsed["title"].(string); ok && strings.TrimSpace(title) != "" {
		return title
	}
	return untitled
}

// isTerminal says whether a standard stream is a terminal.
func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// readPayload reads the event from stdin. A terminal stdin means nobody piped an event in;
// reading it would hang.
func readPayload() string {
	if isTerminal(os.Stdin) {
		return ""
	}
	payload, _ := io.ReadAll(os.Stdin)
	return string(payload)
}

// appendLine appends one line to the ding log.
func appendLine(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFileMode)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(line); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func main() {
	title := titleOf(readPayload())
	if log := os.Getenv("ORCH_DING_LOG"); log != "" {
		stamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		if err := appendLine(log, stamp+" "+title+"\n"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if isTerminal(os.Stdout) {
		fmt.Fprintf(os.Stdout, "ding: %s\n", title)
	}
	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	notify.PlayDing(context.Background(), os.Getenv, exists, run, func(bell string) { fmt.Fprint(os.Stderr, bell) })
}
