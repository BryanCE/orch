package server

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// notifierRingBell writes the terminal bell to a terminal device, as the sound notifier's last resort.
func notifierRingBell(device string) {
	file, err := os.OpenFile(device, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	_, _ = file.WriteString("\a")
	_ = file.Close()
}

// notifierPostWebhook posts a notification payload to a webhook, and reports whether it answered with success.
func notifierPostWebhook(ctx context.Context, url, contentType, payload string, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(payload))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", contentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices, nil
}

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
			return notify.PlayDing(ctx, os.Getenv, notify.ExistingSoundFile, notify.ExecSoundRunner, notifierRingBell)
		},
		Fetch: notifierPostWebhook,
	}
}
