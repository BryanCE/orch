package server

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ProbeNotifiers probes each built-in integration; rejected probes are reported as unavailable.
func ProbeNotifiers(ctx context.Context, getenv func(string) string, settings *types.GlobalSettings, notifiers []types.Notifier) ([]orchd.NotifierChoice, error) {
	choices := make([]orchd.NotifierChoice, len(notifiers))
	var wait sync.WaitGroup
	for index, notifier := range notifiers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			available, err := notifier.Available(settings)
			if err != nil {
				available = false
			}
			metadata := notifier.Metadata()
			fields := make([]orchd.NotifierField, len(metadata.RequiredConfig))
			for fieldIndex, field := range metadata.RequiredConfig {
				fields[fieldIndex] = orchd.NotifierField{Description: field.Description, Label: field.Label, Name: field.Name, Secret: field.Secret}
			}
			remediation := sinks.NotifierRemediation(notifier.Id(), nil, notifier.Remediation(), getenv)
			choices[index] = orchd.NotifierChoice{
				Id:             notifier.Id(),
				Label:          notifier.Label(),
				Available:      available,
				Remediation:    remediation,
				RequiredFields: fields,
			}
		}()
	}
	wait.Wait()
	return choices, nil
}
