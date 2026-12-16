package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CmdUpdate is orch update: what orch's release channel points at, and installing it. orchd checks, installs and restarts itself; this command asks, confirms what ends, and runs doctor's fixes after, as a fresh install does.
func CmdUpdate(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("update", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) > 0 {
		return usageError(invocation)
	}
	client := DaemonClientOf(services)
	update := services.Settings.Effective().Update
	machineMs := MachineMs(client)
	checkMs := update.FetchTimeoutMs + machineMs
	release, err := ReadRpc(ctx, out, client, wire.UpdateCheckCall(), &checkMs)
	if err != nil {
		return err
	}
	if !release.Newer {
		out.Print(fmt.Sprintf("orch %s is the newest %s release.\n", release.Installed, release.Channel))
		return nil
	}
	out.Print(fmt.Sprintf("orch %s is out on the %s channel; you have %s.\n", release.Latest, release.Channel, release.Installed))
	if flags.Has("--check") {
		out.Print("Run orch update to install it.\n")
		return nil
	}
	daemonSettings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	before, err := FetchDaemonStatus(ctx, services.OrchDir, daemonSettings.Daemon.RequestTimeoutMS)
	if err != nil {
		return err
	}
	held := int64(before.Held)
	if err := confirmEndsHeld("update", &held, flags.Has("--yes")); err != nil {
		return err
	}
	out.Print(fmt.Sprintf("Installing %s@%s. orchd restarts on it when it is in.\n", release.Name, release.Latest))
	installMs := update.FetchTimeoutMs + update.InstallTimeoutMs
	done, err := WriteRpc(ctx, out, client, wire.UpdateCall(wire.UpdateParams{Version: release.Latest}), types.WriteGovernance{}, &installMs)
	if err != nil {
		return err
	}
	if !done.Updated {
		out.Print(fmt.Sprintf("orch %s is already the newest %s release.\n", done.Installed, release.Channel))
		return nil
	}
	startedAt := fmt.Sprint(before.StartedAt)
	after, err := waitForDaemon(ctx, services.Now, services.Settings, services.OrchDir, &startedAt)
	if err != nil {
		return err
	}
	out.Print(fmt.Sprintf("orch %s is installed; orchd restarted on it (pid %v).\n", done.Installed, after.Pid))
	return reportDoctorAfterUpdate(ctx, out, client)
}

// reportDoctorAfterUpdate runs doctor's fixes on the freshly installed orch, prints what it changed, and
// sets the exit code when checks still fail.
func reportDoctorAfterUpdate(ctx context.Context, out *output.Output, client types.DaemonClient) error {
	project := util.ProjectRoot(client.Getenv, currentDirectory())
	doctor, err := AskDoctor(ctx, out, client, wire.DoctorParams{Fix: true, Project: project})
	if err != nil {
		return err
	}
	for _, change := range doctor.Changes {
		out.Print("  " + change + "\n")
	}
	failed := countFailedChecks(doctor.Results)
	if failed > 0 {
		out.Print(fmt.Sprintf("orch doctor still finds %d %s after the update; run orch doctor to see them.\n", failed, pluralProblem(failed)))
		return ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}

// countFailedChecks is how many of doctor's results report a failure.
func countFailedChecks(results []orchd.CheckFinding) int {
	failed := 0
	for _, result := range results {
		if string(result.Status) == "fail" {
			failed++
		}
	}
	return failed
}

// pluralProblem is the word "problem" for one failure and "problems" for more.
func pluralProblem(count int) string {
	if count == 1 {
		return "problem"
	}
	return "problems"
}

// currentDirectory is the process's working directory, or empty when it cannot be read.
func currentDirectory() string {
	directory, err := os.Getwd()
	if err != nil {
		return ""
	}
	return directory
}
