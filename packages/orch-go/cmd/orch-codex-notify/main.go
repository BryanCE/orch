// Command orch-codex-notify is Codex's notify program. Codex starts it with the event's JSON as its first
// argument, and it reports the turn to orchd for the agent this session runs as. It prints nothing. It exits 0
// when the session is not an orch agent and when orchd does not answer.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/codex"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// statusParams is the params of a report-status request.
type statusParams struct {
	Key    string             `json:"key"`
	Status codex.NotifyStatus `json:"status"`
}

// resultParams is the params of a report-result request.
type resultParams struct {
	Key    string             `json:"key"`
	Result codex.NotifyResult `json:"result"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
}

// run reports one Codex turn to orchd. A session with no agent credential, or no settings file, has nothing to report.
func run() error {
	key, err := launch.LaunchCredentialValue(os.Getenv)
	if err != nil {
		return err
	}
	if key == nil {
		return nil
	}
	orchDir, err := orchdir.EnvOrchDir(os.Getenv)
	if err != nil {
		return err
	}
	settingsFile := string(settings.SettingsPath(string(orchDir)))
	root, err := settings.ReadSettingsFile(settingsFile)
	if err != nil {
		return err
	}
	if root == nil {
		return nil
	}
	current, err := settings.SettingsFromFile(settingsFile, *root)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	var output *string
	if len(os.Args) > 1 {
		raw := os.Args[1]
		output = &raw
	}
	report := codex.NotifyReports(output, codex.NotifySessionPath(os.Getenv), util.ProjectRoot(os.Getenv, cwd), time.Now().UnixMilli(), current.Daemon.ReportTextChars)
	ctx := context.Background()
	timeoutMs := current.Daemon.ReportTimeoutMS
	if _, err := client.ReportOnce(ctx, orchDir, client.ReportMethodReportStatus, statusParams{Key: *key, Status: report.Status}, timeoutMs); err != nil {
		return err
	}
	if report.Result == nil {
		return nil
	}
	_, err = client.ReportOnce(ctx, orchDir, client.ReportMethodReportResult, resultParams{Key: *key, Result: *report.Result}, timeoutMs)
	return err
}
