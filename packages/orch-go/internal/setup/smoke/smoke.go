// Package smoke ports packages/orch/src/setup/smoke.ts: the closing smoke round-trip of setup.
package smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// smokeAgentName is the name the smoke agent is spawned under.
const smokeAgentName = "orch-smoke"

// spawnHeadlessSmokeAgent spawns one headless agent through the real `orch spawn` path and returns the
// newly-recorded key.
func spawnHeadlessSmokeAgent(ctx context.Context, out *output.Output, services types.Services, cwd, prompt string) (string, error) {
	if err := commands.RegisterCaller(ctx, out, commands.DaemonClientOf(services)); err != nil {
		return "", err
	}
	client := commands.DaemonClientOf(services)
	first, err := commands.ReadFleet(ctx, out, client, true)
	if err != nil {
		return "", err
	}
	before := make(map[string]struct{}, len(first.Views))
	for _, view := range first.Views {
		before[view.Id] = struct{}{}
	}
	if err := spawnindex.CmdSpawn(ctx, out, services, []string{smokeAgentName, "--form", "oneshot", "--dir", cwd, "--prompt", prompt}); err != nil {
		return "", err
	}
	second, err := commands.ReadFleet(ctx, out, client, true)
	if err != nil {
		return "", err
	}
	// The row that was not there before the single-agent spawn IS the smoke agent. The spawn names the
	// form it needs, one that runs with no terminal, and orchd places it on a backend that runs that
	// form: nothing here names or re-checks a backend.
	for _, view := range second.Views {
		if _, known := before[view.Id]; !known {
			return view.Id, nil
		}
	}
	return "", fmt.Errorf("headless spawn recorded no new agent")
}

// smokePrompt is the trivial task the smoke agent is launched on. `orch spawn` adds the worker header.
const smokePrompt = "Reply with the single word: ready"

// readSmokeResult is the result the agent reported, read through orchd; nil until it reports one.
func readSmokeResult(ctx context.Context, out *output.Output, getenv func(string) string, services types.Services, key string) (*string, error) {
	read, err := orchd.NewAgentReadResultVariant(orchd.AgentReadResultVariant{Kind: orchd.AgentReadResultVariantKindResult})
	if err != nil {
		return nil, err
	}
	answer, err := commands.AskDaemon(ctx, out, commands.DaemonClientOf(services), wire.AgentReadCall(wire.AgentReadParams{
		Caller: identity.CallerCredential(getenv), Key: key, Read: read,
	}), nil)
	if err != nil {
		return nil, err
	}
	found, err := foundPresenceResult(answer.Reading)
	if err != nil || found == nil {
		return nil, err
	}
	return payloadText(found.Payload)
}

// foundPresenceResult is the result an agent read found in presence, or nil when the reading is not a
// result, found none, or found one with no payload from another source.
func foundPresenceResult(reading orchd.AgentReading) (*orchd.AgentResultLookupFound, error) {
	variant, err := reading.Variant()
	if err != nil {
		return nil, err
	}
	var result orchd.AgentReadingResult
	switch value := variant.(type) {
	case orchd.AgentReadingLog:
		return nil, nil
	case orchd.AgentReadingResult:
		result = value
	case orchd.AgentReadingScreen:
		return nil, nil
	case orchd.AgentReadingSession:
		return nil, nil
	case orchd.AgentReadingTail:
		return nil, nil
	}
	lookupVariant, err := result.Lookup.Variant()
	if err != nil {
		return nil, err
	}
	var found orchd.AgentResultLookupFound
	switch value := lookupVariant.(type) {
	case orchd.AgentResultLookupFound:
		found = value
	case orchd.ReadMissing:
		return nil, nil
	}
	if found.Source != orchd.ResultSourcePresence || found.Payload == nil {
		return nil, nil
	}
	return &found, nil
}

// payloadText is a result payload as text: a JSON string as its own text, nil when that text is empty,
// and any other JSON value as its compact form.
func payloadText[T any](payload T) (*string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var text string
	if json.Unmarshal(encoded, &text) == nil {
		if text == "" {
			return nil, nil
		}
		return &text, nil
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, encoded); err != nil {
		return nil, err
	}
	compacted := compact.String()
	return &compacted, nil
}

// closeSmokeAgent closes the headless smoke agent through orchd, as a best effort. A leaked headless
// process is reaped by `orch clean`; teardown never masks the verdict.
func closeSmokeAgent(ctx context.Context, out *output.Output, services types.Services, key string) error {
	if _, err := commands.CallDaemon(ctx, out, commands.DaemonClientOf(services), wire.AgentClosedCall(wire.AgentClosedParams{Key: key}), types.WriteGovernance{}, nil); err != nil {
		services.Logger.Error("setup.smoke-close-failed", orchlog.Text("key", key), orchlog.Text("error", err.Error()))
	}
	return nil
}

// awaitSmokeResult holds through orchd until the agent's result is stored or waitMs passes; it is true
// when the result is stored.
func awaitSmokeResult(ctx context.Context, out *output.Output, getenv func(string) string, services types.Services, key string, waitMs int64) (bool, error) {
	client := commands.DaemonClientOf(services)
	hostTimeout, err := verbs.HostCallTimeoutMs(client)
	if err != nil {
		return false, err
	}
	callTimeout := waitMs + hostTimeout
	until, err := orchd.NewWaitUntilResult(orchd.WaitUntilResult{Kind: orchd.WaitUntilResultKind("result")})
	if err != nil {
		return false, err
	}
	waited, err := commands.AskDaemon(ctx, out, client, wire.AgentWaitCall(wire.AgentWaitParams{
		Caller: identity.CallerCredential(getenv), Target: key, Until: until, TimeoutMs: waitMs,
	}), &callTimeout)
	if err != nil {
		return false, err
	}
	return waited.Reached, nil
}

// defaultSmokeSteps are the steps the smoke runs against a real orchd. The timeout is the setting
// timeouts.setup_smoke_ms.
func defaultSmokeSteps(ctx context.Context, out *output.Output, getenv func(string) string, services types.Services) (types.SmokeSteps, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return types.SmokeSteps{}, err
	}
	timeoutMs := settings.Timeouts.SetupSmokeMS
	return types.SmokeSteps{
		SpawnHeadless: func(cwd, prompt string) (string, error) {
			return spawnHeadlessSmokeAgent(ctx, out, services, cwd, prompt)
		},
		Prompt: smokePrompt,
		AwaitResult: func(key string, waitMs int64) (bool, error) {
			return awaitSmokeResult(ctx, out, getenv, services, key, waitMs)
		},
		ReadResultText: func(key string) (*string, error) { return readSmokeResult(ctx, out, getenv, services, key) },
		Cleanup:        func(key string) error { return closeSmokeAgent(ctx, out, services, key) },
		Now:            services.Now,
		TimeoutMs:      orchd.Some(timeoutMs),
	}, nil
}

// withOverrides lays the steps the caller set over the defaults. A step that is nil, a prompt that is
// empty, and a timeout that is nil, are not set. A timeout that points to zero is set.
func withOverrides(defaults, overrides types.SmokeSteps) types.SmokeSteps {
	merged := defaults
	if overrides.SpawnHeadless != nil {
		merged.SpawnHeadless = overrides.SpawnHeadless
	}
	if overrides.Prompt != "" {
		merged.Prompt = overrides.Prompt
	}
	if overrides.ReadResultText != nil {
		merged.ReadResultText = overrides.ReadResultText
	}
	if overrides.Cleanup != nil {
		merged.Cleanup = overrides.Cleanup
	}
	if overrides.Now != nil {
		merged.Now = overrides.Now
	}
	if overrides.AwaitResult != nil {
		merged.AwaitResult = overrides.AwaitResult
	}
	if overrides.TimeoutMs.Set {
		merged.TimeoutMs = overrides.TimeoutMs
	}
	return merged
}

// RunSetupSmoke is the closing smoke round-trip (12.5): spawn a headless agent ON a trivial prompt
// through orchd and read its result back, so "setup completed" means orch can actually deliver work.
// The work goes in at spawn because a detached agent has no TTY to idle on: it runs its prompt and
// exits. It reports the verdict and returns it; setup's exit code is never touched. Every step is
// injectable so the failure paths are testable without a live agent: a step left unset in steps runs
// the real one.
func RunSetupSmoke(ctx context.Context, out *output.Output, getenv func(string) string, services types.Services, cwd string, steps types.SmokeSteps) (bool, error) {
	defaults, err := defaultSmokeSteps(ctx, out, getenv, services)
	if err != nil {
		return false, err
	}
	step := withOverrides(defaults, steps)
	// The defaults always carry the settings timeout, so the merged timeout is never nil.
	timeoutMs := step.TimeoutMs.Value
	key, err := step.SpawnHeadless(cwd, step.Prompt)
	if err != nil {
		message := err.Error()
		services.Logger.Error("setup.smoke-spawn-failed", orchlog.Text("error", message))
		out.Print("Smoke failed: orch could not deliver work - the headless spawn was rejected (" + message + ").\n" +
			"  \"setup completed\" does not yet mean orch can deliver work; check 'orch daemon status'.\n")
		return false, nil
	}
	deadline := step.Now().UnixMilli() + timeoutMs
	var result *string
	stored := false
	if waitMs := deadline - step.Now().UnixMilli(); waitMs > 0 {
		stored, err = step.AwaitResult(key, waitMs)
		if err != nil {
			return false, err
		}
	}
	if stored {
		result, err = step.ReadResultText(key)
		if err != nil {
			return false, err
		}
	}
	if err := step.Cleanup(key); err != nil {
		return false, err
	}
	if result == nil || *result == "" {
		services.Logger.Error("setup.smoke-timeout", orchlog.Text("key", key), orchlog.Int("timeoutMs", timeoutMs))
		seconds := int64(math.Floor(float64(timeoutMs)/float64(units.MSPerSecond) + 0.5))
		out.Print(fmt.Sprintf("Smoke failed: the agent launched but no result came back within %ds - orch did not complete a work round-trip.\n"+
			"  Check the harness auth and 'orch tail %s'.\n", seconds, key))
		return false, nil
	}
	out.Print("Smoke ok - orch spawned a headless agent on a prompt and read its result back. orch can deliver work.\n")
	return true, nil
}
