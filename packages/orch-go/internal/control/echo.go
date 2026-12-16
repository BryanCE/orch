// Package control holds prompts until the harness reports the prompt it took.
package control

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TypedPrompt is a prompt orchd typed into a harness's input, held until the harness reports taking it.
type TypedPrompt struct {
	ID   types.DeliveryId `json:"id"`
	Kind string           `json:"kind"`
	Text string           `json:"text"`
}

// ExpectEcho holds a prompt about to be typed into the target's input.
func (prompts *Prompts) ExpectEcho(target string, prompt TypedPrompt) {
	prompts.mu.Lock()
	defer prompts.mu.Unlock()
	stored := prompt
	prompts.typed[target] = append(prompts.typed[target], &stored)
}

// TakeEcho takes the held prompt with the same normalized text, else the oldest.
func (prompts *Prompts) TakeEcho(target, submitted string) *TypedPrompt {
	prompts.mu.Lock()
	defer prompts.mu.Unlock()
	held := prompts.typed[target]
	wanted := normalized(submitted)
	index := -1
	for i, candidate := range held {
		if normalized(candidate.Text) == wanted {
			index = i
			break
		}
	}
	if index < 0 && len(held) != 0 {
		index = 0
	}
	if index < 0 {
		return nil
	}
	prompt := held[index]
	rest := append(held[:index], held[index+1:]...)
	if len(rest) == 0 {
		delete(prompts.typed, target)
	} else {
		prompts.typed[target] = rest
	}
	return prompt
}

// EchoAwaited reports whether a typed prompt still waits for its echo.
func (prompts *Prompts) EchoAwaited(id types.DeliveryId) bool {
	prompts.mu.Lock()
	defer prompts.mu.Unlock()
	for _, held := range prompts.typed {
		for _, prompt := range held {
			if prompt.ID == id {
				return true
			}
		}
	}
	return false
}

// HeldPrompts returns prompts typed into a target's input that it has not reported taking.
func (prompts *Prompts) HeldPrompts(target string) []*TypedPrompt {
	prompts.mu.Lock()
	defer prompts.mu.Unlock()
	return append([]*TypedPrompt{}, prompts.typed[target]...)
}

// ForgetEchoes drops every held prompt of an agent that is gone.
func (prompts *Prompts) ForgetEchoes(target string) {
	prompts.mu.Lock()
	defer prompts.mu.Unlock()
	delete(prompts.typed, target)
}

func normalized(text string) string {
	var out strings.Builder
	space := false
	for _, char := range text {
		if js.IsSpace(char) {
			space = out.Len() != 0
			continue
		}
		if space {
			out.WriteByte(' ')
			space = false
		}
		out.WriteRune(char)
	}
	return out.String()
}
