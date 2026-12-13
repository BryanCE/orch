package agent

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ThinkingLevel is one effort the model ladder can carry.
type ThinkingLevel = types.ThinkingLevel

// ResolvedModel is a model returned by the harness registry.
type ResolvedModel struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// FindRegistryModel finds a registry model by provider and id.
type FindRegistryModel func(provider, id string) *ResolvedModel

// ResolveRegistryModel resolves a model token, retrying registry misses according to policy.
func ResolveRegistryModel(requested any, find FindRegistryModel, retry types.RetryPolicy) (ResolvedModel, *ThinkingLevel, error) {
	value, ok := requested.(string)
	if !ok {
		return ResolvedModel{}, nil, fmt.Errorf("Model must be a provider/id string")
	}
	split := policy.SplitThinkingSuffix(value)
	slash := strings.IndexByte(split.Bare, '/')
	if slash <= 0 || slash == len(split.Bare)-1 {
		return ResolvedModel{}, nil, fmt.Errorf("Model must be a provider/id string")
	}
	provider, id := split.Bare[:slash], split.Bare[slash+1:]
	label := fmt.Sprintf("Model not in registry (session still booting?): %s", split.Bare)
	attempts := retry.Attempts
	if attempts == 0 {
		attempts = 8
		retry.DelayMs = 250
		retry.Backoff = 1
	}
	for attempt := int64(0); attempt < attempts; attempt++ {
		if model := find(provider, id); model != nil {
			if split.Thinking == nil {
				return *model, nil, nil
			}
			level := types.ThinkingLevel(*split.Thinking)
			return *model, &level, nil
		}
		if attempt+1 < attempts {
			wait := float64(retry.DelayMs)
			for range attempt {
				wait *= retry.Backoff
			}
			if retry.DelayMs > 0 {
				time.Sleep(time.Duration(wait) * time.Millisecond)
			}
		}
	}
	return ResolvedModel{}, nil, fmt.Errorf("%s failed after %d attempts: undefined", label, attempts)
}

// ModelControlDeps supplies the harness operations and reporting callbacks.
type ModelControlDeps struct {
	Find             FindRegistryModel
	SetModel         func(ResolvedModel) error
	GetThinkingLevel func() *ThinkingLevel
	SetThinkingLevel func(ThinkingLevel)
	ReportOutcome    func(types.ControlOutcome) error
	RefreshPresence  func()
}

// ModelControl exposes the model control commands and harness-selection callbacks.
type ModelControl struct {
	ApplyControlCommand   func(model, id string) error
	OnSessionStart        func() error
	OnModelSelect         func(ResolvedModel) error
	OnThinkingLevelSelect func(ThinkingLevel) error
	Reassert              func() error
}

// CreateModelControl creates the extension host's model-delivery applier.
func CreateModelControl(deps ModelControlDeps) ModelControl {
	var pin *ResolvedModel
	var pinThinking *ThinkingLevel
	applying := false
	apply := func(model ResolvedModel, thinking *ThinkingLevel) error {
		applying = true
		defer func() { applying = false }()
		if err := deps.SetModel(model); err != nil {
			return err
		}
		if thinking != nil {
			deps.SetThinkingLevel(*thinking)
		}
		return nil
	}
	applied := func(model ResolvedModel) *types.ControlApplied {
		result := &types.ControlApplied{Model: model.Provider + "/" + model.ID}
		if thinking := deps.GetThinkingLevel(); thinking != nil {
			level := types.ThinkingLevel(*thinking)
			result.Thinking = &level
		}
		return result
	}
	applyCommand := func(model, id string) error {
		resolved, thinking, err := ResolveRegistryModel(model, deps.Find, types.RetryPolicy{})
		outcome := types.ControlOutcome{ID: id, Command: "model", Requested: types.ControlRequested{Model: fmt.Sprint(model)}}
		if err != nil {
			outcome.Error = ptr(err.Error())
		} else if err = apply(resolved, thinking); err != nil {
			outcome.Error = ptr(err.Error())
		} else {
			pin = &resolved
			pinThinking = thinking
			outcome.Applied = applied(resolved)
		}
		if reportErr := deps.ReportOutcome(outcome); reportErr != nil {
			return reportErr
		}
		deps.RefreshPresence()
		return nil
	}
	reassert := func() error {
		if pin == nil || applying {
			return nil
		}
		idBytes := make([]byte, 16)
		if _, err := rand.Read(idBytes); err != nil {
			return err
		}
		id := hex.EncodeToString(idBytes)
		outcome := types.ControlOutcome{ID: id, Command: "model", Requested: types.ControlRequested{Model: policy.ModelSpec(pin.Provider+"/"+pin.ID, stringPointer(pinThinking))}}
		if err := apply(*pin, pinThinking); err != nil {
			outcome.Error = ptr(err.Error())
		} else {
			outcome.Applied = applied(*pin)
		}
		deps.RefreshPresence()
		return deps.ReportOutcome(outcome)
	}
	return ModelControl{ApplyControlCommand: applyCommand, OnSessionStart: reassert, OnModelSelect: func(model ResolvedModel) error {
		if applying || pin == nil || (model.Provider == pin.Provider && model.ID == pin.ID) {
			return nil
		}
		return reassert()
	}, OnThinkingLevelSelect: func(level ThinkingLevel) error {
		if applying || pin == nil || pinThinking == nil || level == *pinThinking {
			return nil
		}
		return reassert()
	}, Reassert: reassert}
}
func ptr(value string) *string { return &value }
func stringPointer(value *ThinkingLevel) *string {
	if value == nil {
		return nil
	}
	text := string(*value)
	return &text
}
