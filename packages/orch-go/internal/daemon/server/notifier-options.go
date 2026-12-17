package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NotifierOptions is what this orchd reads of its own machine to deliver a notification: its
// environment, its files, its processes, its sound player and its network. Doctor's notifier check and
// every notify delivery build their registry with it; a failed delivery is a warning on logger.
func NotifierOptions(logger types.Logger, getenv func(string) string) sinks.NotifierRegistryOptions {
	return sinks.NotifierRegistryOptions{
		Logger:        logger,
		Getenv:        getenv,
		Exists:        sinks.ExistingSoundFile,
		Runner:        run.Exec,
		DingAvailable: func() bool { return sinks.SoundAvailable(getenv) },
		PlayDing: func(ctx context.Context) (bool, error) {
			return sinks.PlayDing(ctx, getenv, sinks.ExistingSoundFile, run.Exec, RingBell)
		},
		Fetch: notify.PostWebhook,
	}
}
