package server

import (
	"context"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// NotifierOptions is what this orchd reads of its own machine to deliver a notification: its
// environment, its files, its processes, its sound player and its network. Doctor's notifier check and
// every notify delivery build their registry with it.
func NotifierOptions(state *DaemonState) notify.NotifierRegistryOptions {
	return notify.NotifierRegistryOptions{
		Logger:        state.Services.Logger,
		Getenv:        os.Getenv,
		Exists:        notify.ExistingSoundFile,
		Runner:        run.Exec,
		DingAvailable: func() bool { return notify.SoundAvailable(os.Getenv) },
		PlayDing: func(ctx context.Context) bool {
			return notify.PlayDing(ctx, os.Getenv, notify.ExistingSoundFile, notify.ExecSoundRunner, RingBell)
		},
		Fetch: notify.PostWebhook,
	}
}
