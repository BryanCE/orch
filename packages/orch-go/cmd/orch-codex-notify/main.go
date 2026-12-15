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
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func main() {
	if err := run(time.Now); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(orchd.ExitCodeFailure)
	}
}

// run reports one Codex turn to orchd. A session with no agent credential, or no settings file, has nothing to report.
func run(now func() time.Time) error {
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
	reg, err := settings.LoadRegistry()
	if err != nil {
		return err
	}
	settingsFile := string(settings.SettingsPath(string(orchDir)))
	root, err := settings.ReadSettingsFile(reg, settingsFile)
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
	report := codex.NotifyReports(output, codex.NotifySessionPath(os.Getenv), util.ProjectRoot(os.Getenv, cwd), now().UnixMilli(), current.Daemon.ReportTextChars)
	ctx := context.Background()
	timeoutMs := current.Daemon.ReportTimeoutMS
	status := orchd.StatusPatch{
		State:       &report.Status.State,
		LastText:    orchd.PatchSetOrKeep(report.Status.LastText),
		SessionPath: orchd.PatchSetOrKeep(report.Status.SessionPath),
		Project:     orchd.PatchSet(report.Status.Project),
		FinishedAt:  orchd.PatchSet(float64(report.Status.FinishedAt)),
	}
	if _, err := client.ReportOnce(ctx, orchDir, wire.ReportStatusCall(wire.ReportStatusParams{Key: *key, Status: status}), timeoutMs); err != nil {
		return err
	}
	if report.Result == nil {
		return nil
	}
	result := orchd.ResultReport{
		Text:        report.Result.Text,
		SessionPath: orchd.PatchSetOrKeep(report.Result.SessionPath),
		FinishedAt:  float64(report.Result.FinishedAt),
	}
	_, err = client.ReportOnce(ctx, orchDir, wire.ReportResultCall(wire.ReportResultParams{Key: *key, Result: result}), timeoutMs)
	return err
}
